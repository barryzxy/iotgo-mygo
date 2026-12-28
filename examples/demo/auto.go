package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pageSize 是示例页一屏最多铺几张卡。
//
// 整表一千五百多张卡铺在一页里，一次重画就是十几秒的布局与绘制；而造参自学本来
// 就要靠「有卡片炸了 -> 推 rev 重画 -> 学到的参数生效」一步步推进，一开窗两者叠在
// 一起，窗口线程就再没空闲处理消息了（表现为打开即卡死）。把一页的卡片数压到这个
// 量级，重画回到百毫秒级，自学几轮就收敛；想看别的包用侧栏或搜索缩小范围。
const pageSize = 60

// demoPage 是示例页：把当前筛选出的导出件铺进一个滚动区，一页最多 pageSize 张。
//
// 整段跑在 body 的 DynamicOn 里，「筛出来是空的」这种判断每轮重画都要重新走一遍，
// 所以这里不必再套一层 ui.Show：重画本身就是那个 if 的触发条件。
func (a *App) demoPage() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	list := a.filtered()
	shown := list
	if len(shown) > pageSize {
		shown = shown[:pageSize]
	}
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		layout.PageHeader("组件示例", layout.PageHeaderOptions{
			Subtitle: fmt.Sprintf("%d 个有示例卡片的导出件 · 本页 %d 条 · 既没写手写示例又造不出参数的只在目录页",
				len(a.items), len(shown)),
			Actions: func() {
				display.Badge(a.pkgLabel(), display.BadgeOptions{})
			},
		}).Style(style.NoShrink(true))
		items := make([]func(), 0, len(shown))
		for i, w := range shown {
			w, n := w, i
			items = append(items, func() { a.card(w, n) })
		}
		layout.ScrollArea(layout.ScrollAreaOptions{}, func() {
			if len(items) == 0 {
				ui.Text("没有匹配的导出件").Style(style.TextColor(style.Palette.TextMuted))
				return
			}
			if rest := len(list) - len(shown); rest > 0 {
				// 截断要说清：否则「全部」看起来就像只有六个包。
				kit.Muted(fmt.Sprintf("还有 %d 条没画：用侧栏选包，或在搜索框里缩小范围", rest)).
					Style(style.FontSize(t.Rem(0.8)))
			}
			layout.AutoGrid(360, items)
		}).Style(style.Grow(1), style.MinHeight(0))
	})
}

// card 是一张组件卡片：名字、中文名、签名、说明，下面是不定高也不会串页的舞台。
//
// 卡片不自己管刷新：造参学到的参数、未渲染的原因都记在 App 上，stage 记完就推
// rev，整片卡片跟着重画一遍。
func (a *App) card(w comp, i int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
		Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			display.Tag(w.pkg, display.TagOptions{})
			typography.Title(w.name)
			if cn := cnName(w.pkg, w.name); cn != "" {
				typography.Subtitle(cn).Style(style.TextColor(style.Palette.TextMuted))
			}
		})
		if w.doc != "" {
			typography.Caption(w.doc).Style(style.TextColor(style.Palette.TextMuted), style.Wrap(true))
		}
		ui.Text(w.pkg+"("+w.params+")").Style(style.Font(theme.MonoFont()), style.FontSize(t.Rem(0.78)), style.TextColor(style.Palette.
			TextMuted))
		a.stage(w, i)
	})
}

// stage 在固定高度的盒子里调用组件：自动造参的件可能撑到几千像素，夹住才不串页。
//
// 这个盒子同时充当锚点元素——需要 anchor/target 的浮层件总得有个东西可贴，
// 舞台盒子比 nil 或上一轮的元素句柄都诚实。
func (a *App) stage(w comp, i int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	key := w.pkg + "." + w.name
	if d, ok := handmade[key]; ok {
		a.handStage(key, d)
		return
	}
	// 舞台高度是主题空间单位算出的常量：它只在主题档位或字号变了之后才会变，而那
	// 两样都推 rev 让整片卡片重画，所以这里不必再挂一条绑定。
	box := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(46)), style.Overflow(style.Clip), style.Padding(t.Space(1)), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Radius(t.Radius))
	if why, bad := a.broken[key]; bad {
		box.Children(func() { a.placeholder(why) })
		return
	}
	if a.halted {
		return // 本轮绘制栈已经不干净，后面的卡片等下一帧。
	}
	// 组件在 box.Children 里画；panic 会让 mygo 跳过还原父节点那一步（element.go 里
	// 那句 c.parent = saved 没加 defer），所以补的说明只能画回同一个 box。
	// 绘制栈脏到本轮结束：下一轮重画时父节点会从 root 重新开始，因此只要再约一次。
	skip := ""
	why := guard(func() { box.Children(func() { skip = a.invoke(w, i, box) }) })
	switch {
	case why != "":
		if a.learn(key, why) || a.learnBlank(key, why) {
			// 从这次失败里学到了参数该怎么造：不记成未渲染，下一轮重画这张卡。
			a.halted = true
			// 视图体里不直接写信号：约到下一轮，让造参自学的新参数生效。
			c.Post(a.bump)
			return
		}
		a.broken[key], a.halted = why, true
		a.note(key + " " + why)
		box.Children(func() { a.placeholder(why) })
		c.Post(a.bump)
	case skip != "":
		a.broken[key] = skip
		box.Children(func() { a.placeholder(skip) })
	}
}

// handStage 把表里那段手写示例画进舞台：外框与自动舞台一致，里面换成宿主自己写的
// 用法。容器取 Column 而不是 Box，示例里的 Grow(1) 才有个能撑满的纵向父节点。
//
// 手写件照样兜 panic 并记进 broken：这里崩了只可能是库改了签名而示例没跟上，那是
// 真信号，比整页没了有用；测试那边（handmade_test.go）不兜，直接红给你看。
func (a *App) handStage(key string, d handDemo) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	space := d.space
	if space == 0 {
		space = 46
	}
	// 与自动舞台同一档内衬与高度：手写示例的高度跟着 d.space 走，理由同 stage。
	box := ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(space)), style.Overflow(style.Clip), style.Padding(t.Space(1)), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border), style.Radius(t.Radius))
	if why, bad := a.broken[key]; bad {
		// 崩过一次就只摆占位：下面那条 c.Post(a.bump) 是自愈用的，而手写示例没有
		// 「学到新参数」这一说，重试只会每轮再崩一次——整页拖在崩—重画里出不来，
		// 一路把窗口的样式表撑爆（一座窗超过 4M 个 distinct style 就直接 panic）。
		box.Children(func() { a.placeholder(why) })
		return
	}
	if why := guard(func() { box.Children(func() { d.draw(a) }) }); why != "" {
		a.broken[key], a.halted = why, true
		a.note(key + "（手写示例）" + why)
		box.Children(func() { a.placeholder(why) })
		// 视图体里不直接写信号：约到下一轮，让占位顶替掉那份炸掉的绘制栈。
		c.Post(a.bump)
	}
}

// invoke 用反射调用一个组件，返回造不出来的那位参数（空串表示调用已成）。
// 组件画进当前父节点就走，返回值不接。
//
// 1.0 的件不收 *ui.Context：实参从第 0 位起就是签名里那几个，c 由件自己问
// ui.Current()。回调参数里出现的 *ui.Context 仍由 seeder 填——那是回调的入参，
// 不是首参。
func (a *App) invoke(w comp, i int, anchor ui.Element) string {
	c := ui.Current()
	v := reflect.ValueOf(w.fn)
	t := v.Type()
	s := newSeeder(a, w, i, anchor)
	args := make([]reflect.Value, 0, t.NumIn())
	for j := 0; j < t.NumIn(); j++ {
		val, ok := s.value(t.In(j), s.argAt(j))
		if !ok {
			return "参数 " + t.In(j).String() + " 造不出来"
		}
		args = append(args, val)
	}
	a.texts[w.pkg+"."+w.name] = s.texts
	// 记下这一趟留空过哪些 Options 文案字段：件若因此报 "needs a label" 一类，
	// learnBlank 只回退这里点过名的路径，没留空过的报错与留空策略无关。
	a.blankPaths[w.pkg+"."+w.name] = s.blankPaths
	// 定点覆盖在造完全部实参之后落地：库里那些「份额相加不能超一」「下标必须真的在
	// 列表里」的条件写在件里、名字上没有，反射推不出来，只能按路径点名给值（seedfix.go）。
	// 路径没落地的直接把原因喊出来，宁可卡片显示未渲染，也不让一条写错的覆盖静默失效。
	if bad := a.applyFixes(w.pkg+"."+w.name, args); len(bad) > 0 {
		return "覆盖表没落地：" + strings.Join(bad, "、")
	}
	v.Call(args)
	// overlay 件起始关闭（见 seeder.pointer），卡片补一个触发钮：点了才把
	// 窗口级 open 翻 true。指针缓存在 holds 里，重画时同一份回来，件才看得见它
	// 已经打开；遮罩靠它自己的背景点击/关闭钮收掉，收掉之后这颗钮还在，能再开。
	if s.openPtr != nil {
		theme := ui.Untrack(c.Theme)
		btn := ui.ButtonBase().Label("打开 "+w.name).Style(style.Padding(theme.Space(1), theme.Space(3)), style.Radius(theme.Radius))
		btn.Children(func() { ui.Text("打开 "+w.name).Style(style.FontWeight(style.Bold), style.SingleLine(true)) })
		btn.OnClick(func() {
			// *s.openPtr 是件绑的那份指针：写回它就是件下次构建时读到的值。
			*s.openPtr = true
			a.bump()
		})
	}
	return ""
}

// noIcon 是 icon 包对未知图标名的原文。图标名散落在几十种参数与字段名里
// （name、mark、icon、glyph…），靠猜必然漏，只能让组件自己报。
var noIcon = regexp.MustCompile(`^icon: no icon (.+)$`)

// learn 把一次失败变成下一轮的正确参数：认出报错的文本是哪一位填进去的，
// 就把那一位记成「要填图标名」，抹掉这一件持有的指针，让下一帧重画这张卡片。
func (a *App) learn(key, why string) bool {
	m := noIcon.FindStringSubmatch(strings.SplitN(why, "\n", 2)[0])
	if m == nil {
		return false
	}
	paths, ok := a.texts[key][m[1]]
	if !ok || a.attempts[key] >= 4 {
		return false
	}
	a.attempts[key]++
	if a.iconed[key] == nil {
		a.iconed[key] = map[string]bool{}
	}
	for _, p := range paths {
		a.iconed[key][p] = true
	}
	// 文本已经画进持有的指针里，不抹掉就学不到。
	for held := range a.holds {
		if strings.HasPrefix(held, key+"#") {
			delete(a.holds, held)
		}
	}
	a.note(key + "：学到 " + strings.Join(paths, "、") + " 要填图标名")
	return true
}

// guard 把 panic 变成一句原因文本。上游把参数校验写成 panic，一个件炸了
// 不能带走整页，所以每张卡片自己兜住。
func guard(fn func()) (why string) {
	defer func() {
		if p := recover(); p != nil {
			why = fmt.Sprint(p)
		}
	}()
	fn()
	return ""
}

// placeholder 说明这张卡片为什么没有活组件。
//
// 间距与字号同样是主题算出来的常量，档位一变整片卡片就重画，不必挂绑定。
func (a *App) placeholder(why string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		display.Badge("未渲染", display.BadgeOptions{Variant: display.BadgeWarning})
		ui.Text(why).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.TextMuted))
	})
}
