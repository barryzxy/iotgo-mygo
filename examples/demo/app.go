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

// pageSize 是一页几张卡片。再多一屏放不下，反射造参也白干。
const pageSize = 12

// keepNotes 是状态栏留几条组件事件。kit.Log 每点一下都写，再多就没人看。
const keepNotes = 4

// App 是示例浏览器的跨帧状态：选中的包与页签、搜索词、主题选项，以及反射造出来
// 的指针参数。元素句柄一律不存——它们只在本轮绘制里有效。
type App struct {
	nav   int    // 侧栏下标，0 是「全部」
	tab   int    // 0 示例、1 目录、2 主题
	query string // 搜索词，指针绑给 input.SearchInput
	page  int    // 1 起，navigation.Pager 的页码从 1 数

	notes  []string // kit.Log 捕获到的组件事件
	mirror bool     // 事件同时写终端

	mode      int     // 0 跟随系统、1 浅色、2 深色
	accent    int     // 强调色下标，-1 用系统强调色
	fontIdx   int     // 字号档位下标
	radiusIdx int     // 圆角档位下标
	thin      bool    // 细滚动条
	cues      bool    // 组件音效
	volume    float64 // 音量
	holdName  string  // 主题页输入框的绑定值：控件吃指针，得跨帧活着

	applied ui.Color // 这一帧真装出去的强调色，装错了一看就知道
	dark    bool     // 这一帧真装出去的是不是深色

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
}

func newApp() *App {
	a := &App{
		accent: -1, holds: map[string]any{}, broken: map[string]string{},
		iconed: map[string]map[string]bool{}, texts: map[string]map[string][]string{},
		attempts: map[string]int{}, volume: sound.Volume(), cues: sound.Enabled(),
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
func (a *App) note(msg string) {
	a.notes = append(a.notes, msg)
	if len(a.notes) > keepNotes {
		a.notes = a.notes[len(a.notes)-keepNotes:]
	}
}

// callable 判断注册表条目能否在帧内自动调用：首参是 *ui.Context、返回 ui.Element，
// 且每个参数都造得出值。造不出来的（要宿主自备元素、路由、画笔）只在目录页出现。
func callable(w comp) bool {
	v := reflect.ValueOf(w.fn)
	if v.Kind() != reflect.Func || v.Type().IsVariadic() {
		return false
	}
	t := v.Type()
	if t.NumIn() < 1 || t.In(0) != typeContext || t.NumOut() < 1 || t.Out(0) != typeElement {
		return false
	}
	s := &seeder{app: &App{holds: map[string]any{}}}
	for i := 1; i < t.NumIn(); i++ {
		if !s.ok(t.In(i), s.argAt(i)) {
			return false
		}
	}
	return true
}

// view 是窗口根视图：主题在这里装（这里是唯一的安装点），然后交给 AppFrame。
func (a *App) view(c *ui.Context) {
	a.halted = false
	a.install(c)
	layout.AppFrame(c, func() { a.topBar(c) }, func() { a.body(c) }, func() { a.statusBar(c) })
}

// body 是侧栏加主区。主区按页签换页，两侧都要 MinWidth/MinHeight 归零，
// 否则长内容会把窗口撑到没有边界。
func (a *App) body(c *ui.Context) {
	ui.Row(c).Grow(1).FillWidth().MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		a.sidebar(c)
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			switch a.tab {
			case 1:
				a.catalogPage(c)
			case 2:
				a.themePage(c)
			default:
				a.demoPage(c)
			}
		})
	})
}

// filtered 是当前页要渲染的组件：先按侧栏选中的包，再按搜索词，最后分页。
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
		if q != "" && !strings.Contains(strings.ToLower(w.pkg+" "+w.name+" "+w.doc+" "+w.params), q) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// bounds 把页码夹进 [1, pages]：navigation.Pager 对越界页码是 panic 而非裁剪。
func (a *App) bounds(n int) (page, pages, from, to int) {
	pages = max(1, (n+pageSize-1)/pageSize)
	a.page = min(max(a.page, 1), pages)
	page = a.page
	from = (page - 1) * pageSize
	to = min(from+pageSize, n)
	return
}
