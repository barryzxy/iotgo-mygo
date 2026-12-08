package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"

	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// comp 是 tools/demogen 扫出来的一个导出件。字段顺序必须与 registry_gen.go 里
// 的字面量一致：包、名字、参数表、文档首行、函数值。
type comp struct {
	pkg    string
	name   string
	params string
	doc    string
	fn     any
}

// keepNotes 是状态栏留几条组件事件。kit.Log 每点一下都写，再多就没人看。
const keepNotes = 4

// App 是示例浏览器的跨帧状态：选中的包与页签、搜索词、主题选项，以及反射造出来
// 的指针参数。元素句柄一律不存——它们只在本轮绘制里有效。
//
// 视图在 1.0 里只跑一次，所以「每帧重读一遍」换成了信号：库件的指针参数照旧留在
// 普通字段（它们绑的就是指针），改动由 OnChange/OnClick 记到 rev 上，再由
// ui.DynamicOn 决定哪一块重画。裸字段只给库件与不参与重画的读法用。
type App struct {
	nav   int    // 侧栏下标，0 是「全部」；navigation.SideNav 吃裸指针
	tab   int    // 0 示例、1 目录、2 主题；choice.Segments 吃裸指针
	query string // 搜索词；input.SearchField 吃裸指针

	notes  []string // kit.Log 捕获到的组件事件
	mirror bool     // 事件同时写终端

	mode      int                 // 0 跟随系统、1 浅色、2 深色
	accent    int                 // 强调色下标，-1 用系统强调色
	fontIdx   int                 // 字号档位下标
	radiusIdx int                 // 圆角档位下标
	thin      bool                // 细滚动条
	cues      bool                // 组件音效
	volume    *ui.Signal[float64] // 音量：ui.Slider 在 1.0 里只吃信号
	holdName  string              // 主题页输入框的绑定值：控件吃指针，得跨帧活着

	applied   style.Color // 这一帧真装出去的强调色，装错了一看就知道
	dark      bool        // 这一帧真装出去的是不是深色
	themeMode int         // 已经装进窗口的明暗档位，-1 表示还没碰过主题

	holds  map[string]any    // 指针参数缓存，控件才有状态可维持
	broken map[string]string // 自动造参失败的组件与原因
	halted bool              // 本轮已有一个组件把绘制栈炸了，后面的卡片下一帧再试

	// iconed / texts / attempts 是造参的自学机制：图标名之类的参数从名字推不出来，
	// 就等组件 panic 把填错的文本喊出来，记住是哪一位，下一帧换个造法。
	iconed   map[string]map[string]bool     // 组件 -> 要填图标名的参数路径
	texts    map[string]map[string][]string // 组件 -> 造出的文本 -> 填过的路径
	attempts map[string]int                 // 同一件学几次就罢手，别反复重画

	pkgs  []string // 出现过的包名，按字母序
	items []comp   // 能自动渲染的组件

	// rev 是主区的代数：侧栏、页签、搜索词、主题档位变了，或某张卡学到了新参数，
	// 就 +1。视图只跑一次，DynamicOn 得看见一个会变的值才知道该重画哪一块。
	rev *ui.Signal[int]
	// notesRev 只推状态栏：组件事件点一下就来一条，让主区跟着重画会把卡片里那个
	// 正在打字的输入框焦点一起丢掉。
	notesRev *ui.Signal[int]
}

func newApp() *App {
	a := &App{
		accent: -1, holds: map[string]any{}, broken: map[string]string{},
		iconed: map[string]map[string]bool{}, texts: map[string]map[string][]string{},
		attempts: map[string]int{}, cues: sound.Enabled(),
		volume: ui.NewSignal(sound.Volume()), rev: ui.NewSignal(0), notesRev: ui.NewSignal(0),
		themeMode: -1,
	}
	seen := map[string]bool{}
	for _, w := range comps {
		if !seen[w.pkg] {
			seen[w.pkg] = true
			a.pkgs = append(a.pkgs, w.pkg)
		}
		if callable(w) {
			a.items = append(a.items, w)
		}
	}
	// 组件事件走 slog.Debug：装上自己的 handler 才能进状态栏，同时让默认
	// logger 放行 Debug 级别，否则记录在进 handler 之前就被丢掉了。
	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.SetDefault(slog.New(hook{app: a}))
	return a
}

// hook 把 kit.Log 的事件收进状态栏：demo 的价值之一就是看见控件在报什么。
type hook struct{ app *App }

func (h hook) Enabled(_ context.Context, l slog.Level) bool { return l <= slog.LevelDebug }

func (h hook) Handle(_ context.Context, r slog.Record) error {
	h.app.note(r.Message)
	if h.app.mirror {
		fmt.Fprintf(os.Stderr, "%s %s\n", r.Level, r.Message)
	}
	return nil
}

func (h hook) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h hook) WithGroup(string) slog.Handler { return h }

// note 留最近几条组件事件；超出就从头丢，状态栏只看得到最新的。
//
// 事件都从控件的事件处理里来，也就是窗口线程上，所以这里直接推状态栏那条信号。
// 只推 notesRev 不推 rev：点一下控件就把主区整片重画，会把卡片里正在编辑的输入框
// 焦点一起丢掉，那就不是「看看它报什么事件」而是「一点就断」。
func (a *App) note(msg string) {
	a.notes = append(a.notes, msg)
	if len(a.notes) > keepNotes {
		a.notes = a.notes[len(a.notes)-keepNotes:]
	}
	a.notesRev.Set(a.notesRev.Peek() + 1)
}

// bump 记一次「主区该重画了」：视图只跑一次，状态变化得落在信号上。
//
// 状态栏也一起推，因为未渲染条数与主题摘要跟着主区一起变；两条都是普通计数，
// 加一就够，不必读回原值去算。
func (a *App) bump() {
	a.rev.Set(a.rev.Peek() + 1)
	a.notesRev.Set(a.notesRev.Peek() + 1)
}

// bumpLater 把重画约到下一轮：指针绑定的库件（分段、开关）让用户改的是件自己那份
// 信号，再经由一条 watch 写回宿主变量。若在同一个回调里就推 rev，包着控件的那块
// DynamicOn 会当场重画，那条写回 watch 还没跑到就随旧树一起被拆掉，宿主的档位永远
// 停在旧值（主题页选「深色」选不动就是这么来的）。约到下一轮，写回先落地。
func (a *App) bumpLater() {
	ui.Current().Post(a.bump)
}

// callable 判断注册表条目能否在帧内自动调用：返回 ui.Element，且每个参数都造得出
// 值。造不出来的（要宿主自备元素、路由、画笔）只在目录页出现。
//
// 1.0 的件不再收 *ui.Context：它们自己问 ui.Current()，所以「首参是不是 c」不再是
// 判据，只剩返回类型与参数造不造得出来。仍收 c 的那两位（chat.Turn 的内容回调、
// theme.Paint）把 c 当普通参数走，typeContext 在 seeder 里照样造得出。
func callable(w comp) bool {
	v := reflect.ValueOf(w.fn)
	if v.Kind() != reflect.Func || v.Type().IsVariadic() {
		return false
	}
	t := v.Type()
	if t.NumOut() < 1 || t.Out(0) != typeElement {
		return false
	}
	s := &seeder{app: &App{holds: map[string]any{}}}
	for i := 0; i < t.NumIn(); i++ {
		if !s.ok(t.In(i), s.argAt(i)) {
			return false
		}
	}
	return true
}

// view 是窗口根视图：主题在这里装（这里是唯一的安装点），然后交给 AppFrame。
//
// 1.0 里它只跑一次，所以这里只搭骨架：标题、侧栏、搜索框这些不随状态换形状的件
// 都画一次；会变的那几块各自套 ui.DynamicOn，跟着信号重画。
func (a *App) view() {
	a.install()
	layout.AppFrame(func() { a.topBar() }, func() { a.body() }, func() { a.statusBar() })
}

// body 是侧栏加主区。主区按 rev 重画：侧栏、页签、搜索词、主题档位与造参自学
// 都在它的键上，改一处只换主区那一块，标题栏与搜索框不跟着重建。
//
// 两侧都要 MinWidth/MinHeight 归零，否则长内容会把窗口撑到没有边界。
func (a *App) body() {
	ui.Row().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
		a.sidebar()
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			ui.DynamicOn(a.rev.Get, func(int) {
				// 每一轮重画都算新的一帧：上一轮炸掉的绘制栈已经翻篇，卡片的
				// 暂停闸门从这里放行。0.11 里这句是帧开头的 a.halted = false。
				a.halted = false
				// 主题档位可能刚被改过：先装出去，这一轮的 token 才是新的。
				a.install()
				switch a.tab {
				case 1:
					a.catalogPage()
				case 2:
					a.themePage()
				default:
					a.demoPage()
				}
			})
		})
	})
}

// filtered 是当前要渲染的组件：先按侧栏选中的包，再按搜索词，全部单页铺开。
func (a *App) filtered() []comp {
	pkg := ""
	if a.nav > 0 && a.nav <= len(a.pkgs) {
		pkg = a.pkgs[a.nav-1]
	}
	q := strings.ToLower(strings.TrimSpace(a.query))
	var out []comp
	for _, w := range a.items {
		if pkg != "" && w.pkg != pkg {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(w.pkg+" "+w.name+" "+w.doc+" "+w.params+" "+cnName(w.pkg, w.name)), q) {
			continue
		}
		out = append(out, w)
	}
	return out
}
