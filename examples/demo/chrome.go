package main

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pkgIcons 给每个包一个稳定的 Lucide 图标名。图标只省宽度，标签仍是包名本身，
// 名字全部核过存在于 icon/svg，否则 icon.Must 会直接 panic。
//
// 新包进来时记得补这里；navItems 还有一层兜底，漏配不会拖垮整条侧栏。
var pkgIcons = map[string]string{
	"account": "circle-user", "agent": "bot", "ansi": "square-terminal",
	"brand": "badge-check", "button": "mouse-pointer-click",
	"chart": "chart-line", "chat": "message-circle", "choice": "list-checks",
	"code": "code", "color": "palette", "components": "qr-code", "content": "file-text",
	"dashboard": "layout-dashboard", "data": "table", "datetime": "calendar",
	"desktop": "monitor", "devtools": "terminal", "diagram": "network",
	"display": "layout-grid", "feedback": "alert-circle", "files": "folder",
	"finance": "dollar-sign", "flag": "flag", "flow": "workflow",
	"form": "clipboard-list", "formula": "sigma", "fuzzy": "shuffle", "fx": "sparkles",
	"game": "gamepad", "geo": "map", "health": "heart-pulse", "home": "home",
	"icon": "shapes", "input": "keyboard", "kit": "puzzle", "layout": "layout",
	"learn": "book-open", "mail": "mail", "marketing": "megaphone", "media": "image",
	"mdstream": "feather", "motion": "activity", "navigation": "compass", "overlay": "layers",
	"packager": "package", "project": "clipboard-check", "schedule": "clock",
	"series": "list-ordered", "shop": "shopping-cart", "social": "users",
	"sound": "volume-2", "theme": "sun", "tileproj": "map-pin", "tonal": "audio-waveform",
	"typography": "type",
}

// navItems 是侧栏条目：第一项「全部」，其余按字母序列出所有包。
func (a *App) navItems() []navigation.NavItem {
	out := make([]navigation.NavItem, 0, len(a.pkgs)+1)
	out = append(out, navigation.NavItem{Label: "全部", Icon: "layout-grid"})
	for _, p := range a.pkgs {
		ic := pkgIcons[p]
		if ic == "" {
			// 新包还没配图时的兜底：宁可用通用图标也不能让 icon.Must 拿空名 panic。
			ic = "package"
		}
		out = append(out, navigation.NavItem{Label: p, Icon: ic})
	}
	return out
}

// pkgLabel 是侧栏当前选中的包名，供角标与状态栏回显。
func (a *App) pkgLabel() string {
	if a.nav <= 0 || a.nav > len(a.pkgs) {
		return "全部包"
	}
	return a.pkgs[a.nav-1]
}

// sidebar 是可滚动的包列表。SideNav 自带固定宽度，外层再给一点余量放滚动条。
//
// 选中态由库件写回裸指针，再靠 OnChange 推 rev：指针回灌只到 a.nav 为止，主区
// 想知道「换包了」只能靠这条通知，不能每帧把指针读回来比对。
func (a *App) sidebar() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(t.Space(64)), s.NoShrink(true), s.MinHeight(0)).Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			navigation.SideNav("组件包", a.navItems(), &a.nav).Key("demo/nav").OnChange(a.bump)
		})
	})
}

// topBar 是标题、搜索与页签。搜索框绑 a.query，指针绑定即双向同步；过滤还要跟着
// 输入走，所以另挂一条 OnChange 推 rev。
//
// 搜索框与页签故意留在 DynamicOn 外面：它们一被重画，输入焦点、光标与滑块的拖动
// 状态就没了，边打边过滤会变成打一个字断一次。要跟着状态换的内容都各自包一层。
func (a *App) topBar() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	layout.Bar(func() {
		ui.Icon(icon.Must("component")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.Accent))
		// 字号档位会换掉 theme.Rem，这一列的说明文字得按新主题重配一次字号。
		ui.DynamicOn(a.rev.Get, func(int) {
			ui.Column().Style(s.Gap(0)).Children(func() {
				typography.Title("iotgo-mygo 组件示例")
				kit.Muted("示例页自动渲染活组件，目录页全量可查").Style(s.FontSize(t.Rem(0.8)))
			})
		})
		ui.DynamicOn(a.rev.Get, func(int) {
			display.Badge(a.pkgLabel(), display.BadgeOptions{Variant: display.BadgeAccent})
		})
	}, func() {
		// 宽度必须由这里给死：Bar 的中槽是按内容宽（auto）摆的，而 input 族自己写的是
		// Width(Fill)，在 auto 宽父里只会算出 0，整条搜索框塌成只剩一个放大镜图标
		// （点击命中区也是 0 宽，点了没反应）。给个确定宽度，父槽才会被撑开。
		input.SearchField(&a.query, input.SearchFieldOptions{Placeholder: "搜索包名、组件名或说明"}).
			Style(s.Width(t.Space(56)), s.Shrink(1), s.MinWidth(t.Space(28))).Key("demo/search").OnChange(a.bump)
	}, func() {
		choice.Segments("视图", []string{"示例", "目录", "主题"}, &a.tab).Key("demo/tabs").OnChange(a.bump)
	}).Style(s.NoShrink(true))
}

// statusBar 汇总规模、当前位置与最近事件。事件来自 kit.Log：点控件就能看到。
//
// 它跟着 notesRev 走，不跟 rev：组件事件点一下就来一条，主区要是跟着它重画，
// 卡片里正在打的字就会断。未渲染条数与主题摘要在 bump 里会一起推 notesRev，
// 所以这里一条信号就够。
func (a *App) statusBar() {
	ui.DynamicOn(a.notesRev.Get, func(int) {
		c := ui.Current()
		t := ui.Untrack(c.Theme)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			kit.Muted(fmt.Sprintf("%d 个包 · %d 条导出件 · %d 条可自动渲染", len(a.pkgs), len(entries), len(a.items))).Style(s.FontSize(t.Rem(0.8)))
			kit.Muted(fmt.Sprintf("%d 条未渲染", len(a.broken))).Style(s.FontSize(t.Rem(0.8)))
			kit.Muted(a.themeLabel()).Style(s.FontSize(t.Rem(0.8)))
			if sound.Enabled() {
				kit.Muted("音效开").Style(s.FontSize(t.Rem(0.8)))
			}
			ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Justify(s.End)).Children(func() {
				kit.Muted(a.lastNote()).Style(s.FontSize(t.Rem(0.8)))
			})
		})
	})
}

// lastNote 把最近三条组件事件拼成一行，从新到旧。
func (a *App) lastNote() string {
	if len(a.notes) == 0 {
		return "点一个控件看看它报什么事件"
	}
	var out []string
	for i := len(a.notes) - 1; i >= 0 && len(out) < 3; i-- {
		out = append(out, strings.TrimPrefix(a.notes[i], "crychic: "))
	}
	return strings.Join(out, " · ")
}
