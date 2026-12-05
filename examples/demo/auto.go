package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/ui"
)

// demoPage 是示例页：把当前筛选出的导出件全放进一个滚动区，不翻页。
func (a *App) demoPage(c *ui.Context) {
	list := a.filtered()
	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		layout.PageHeader(c, "组件示例", layout.PageHeaderOptions{
			Subtitle: fmt.Sprintf("%d 个可自动渲染的导出件 · 单页滚动查看 · 造不出参数的只在目录页",
				len(a.items)),
			Actions: func() {
				display.Badge(c, a.pkgLabel(), display.BadgeOptions{})
			},
		}).Shrink(0)
		items := make([]func(), 0, len(list))
		for i, w := range list {
			w, n := w, i
			items = append(items, func() { a.card(c, w, n) })
		}
		layout.ScrollArea(c, layout.ScrollAreaOptions{}, func() {
			if len(items) == 0 {
				ui.Text(c, "没有匹配的导出件").TextColor(c.Theme().TextMuted)
				return
			}
			layout.AutoGrid(c, 360, items)
		}).Grow(1).MinHeight(0)
	})
}

// card 是一张组件卡片：名字、中文名、签名、说明，下面是不定高也不会串页的舞台。
func (a *App) card(c *ui.Context, w comp, i int) {
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(t.Space(2)).Padding(t.Space(3)).Radius(t.Radius).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
			display.Tag(c, w.pkg, display.TagOptions{})
			typography.Title(c, w.name)
			if cn := cnName(w.pkg, w.name); cn != "" {
				typography.Subtitle(c, cn).TextColor(t.TextMuted)
			}
		})
		if w.doc != "" {
			typography.Caption(c, w.doc).TextColor(t.TextMuted).Wrap()
		}
		ui.Text(c, w.pkg+"("+w.params+")").Font(theme.MonoFont()).FontSize(t.Rem(0.78)).
			TextColor(t.TextMuted).Wrap()
		a.stage(c, w, i)
	})
}

// stage 在固定高度的盒子里调用组件：自动造参的件可能撑到几千像素，夹住才不串页。
//
// 这个盒子同时充当锚点元素——需要 anchor/target 的浮层件总得有个东西可贴，
// 舞台盒子比 nil 或上一轮的元素句柄都诚实。
func (a *App) stage(c *ui.Context, w comp, i int) {
	t := c.Theme()
	key := w.pkg + "." + w.name
	if d, ok := handmade[key]; ok {
		a.handStage(c, key, d)
		return
	}
	box := ui.Box(c).FillWidth().Height(t.Space(46)).Clip().Padding(t.Space(1)).
		Background(t.Background).Border(1, t.Border).Radius(t.Radius)
	if why, bad := a.broken[key]; bad {
		box.Children(func() { a.placeholder(c, why) })
		return
	}
	if a.halted {
		return // 本轮绘制栈已经不干净，后面的卡片等下一帧。
	}
	// 组件在 box.Children 里画；panic 会让 mygo 跳过还原父节点那一步（element.go 里
	// 那句 c.parent = saved 没加 defer），所以补的说明只能画回同一个 box。
	// 绘制栈脏到本轮结束：下一帧开头 c.parent 会重置回 root，因此只要再约一帧。
	skip := ""
	why := guard(func() { box.Children(func() { skip = a.invoke(c, w, i, box) }) })
	switch {
	case why != "":
		if a.learn(key, why) {
			// 从这次失败里学到了参数该怎么造：不记成未渲染，下一帧重画这张卡。
			a.halted = true
			c.Invalidate()
			return
		}
		a.broken[key], a.halted = why, true
		a.note(key + " " + why)
		box.Children(func() { a.placeholder(c, why) })
		c.Invalidate()
	case skip != "":
		a.broken[key] = skip
		box.Children(func() { a.placeholder(c, skip) })
	}
}

// handStage 把表里那段手写示例画进舞台：外框与自动舞台一致，里面换成宿主自己写的
// 用法。容器取 Column 而不是 Box，示例里的 Grow(1) 才有个能撑满的纵向父节点。
//
// 手写件照样兜 panic 并记进 broken：这里崩了只可能是库改了签名而示例没跟上，那是
// 真信号，比整页没了有用；测试那边（handmade_test.go）不兜，直接红给你看。
func (a *App) handStage(c *ui.Context, key string, d handDemo) {
	t := c.Theme()
	space := d.space
	if space == 0 {
		space = 46
	}
	box := ui.Column(c).FillWidth().Height(t.Space(space)).Clip().Padding(t.Space(1)).
		Background(t.Background).Border(1, t.Border).Radius(t.Radius)
	if why := guard(func() { box.Children(func() { d.draw(c) }) }); why != "" {
		a.broken[key], a.halted = why, true
		a.note(key + "（手写示例）" + why)
		box.Children(func() { a.placeholder(c, why) })
		c.Invalidate()
	}
}

// invoke 用反射调用一个组件，返回造不出来的那位参数（空串表示调用已成）。
// 组件画进当前父节点就走，返回值不接。
func (a *App) invoke(c *ui.Context, w comp, i int, anchor ui.Element) string {
	v := reflect.ValueOf(w.fn)
	t := v.Type()
	s := newSeeder(a, c, w, i, anchor)
	args := make([]reflect.Value, 0, t.NumIn())
	args = append(args, reflect.ValueOf(c))
	for j := 1; j < t.NumIn(); j++ {
		val, ok := s.value(t.In(j), s.argAt(j))
		if !ok {
			return "参数 " + t.In(j).String() + " 造不出来"
		}
		args = append(args, val)
	}
	a.texts[w.pkg+"."+w.name] = s.texts
	v.Call(args)
	// overlay 件起始关闭（见 seeder.pointer），卡片补一个触发钮：点了才把
	// 窗口级 open 翻 true，弹出来的遮罩靠它自己的背景点击/关闭钮收掉。
	if s.openPtr != nil && !*s.openPtr {
		t := c.Theme()
		btn := ui.ButtonBase(c).Label("打开 "+w.name).Padding(t.Space(1), t.Space(3)).Radius(t.Radius)
		btn.Children(func() { ui.Text(c, "打开 "+w.name).Bold().SingleLine() })
		if btn.Clicked() {
			*s.openPtr = true
			c.Invalidate()
		}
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
func (a *App) placeholder(c *ui.Context, why string) {
	t := c.Theme()
	ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		display.Badge(c, "未渲染", display.BadgeOptions{Variant: display.BadgeWarning})
		ui.Text(c, why).FontSize(t.Rem(0.85)).TextColor(t.TextMuted).Wrap()
	})
}
