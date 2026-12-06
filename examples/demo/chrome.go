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
func (a *App) sidebar(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(t.Space(64)).Shrink(0).MinHeight(0).Children(func() {
		ui.Scroll(c).Fill().Children(func() {
			c.Key("demo/nav")
			navigation.SideNav(c, "组件包", a.navItems(), &a.nav)
		})
	})
}

// topBar 是标题、搜索与页签。搜索框绑 a.query，指针绑定即双向同步，不必挂回调。
func (a *App) topBar(c *ui.Context) {
	t := c.Theme()
	layout.Bar(c, func() {
		ui.Icon(c, icon.Must("component")).Size(20, 20).TextColor(t.Accent)
		ui.Column(c).Gap(0).Children(func() {
			typography.Title(c, "iotgo-mygo 组件示例")
			kit.Muted(c, "示例页自动渲染活组件，目录页全量可查").FontSize(t.Rem(0.8))
		})
		display.Badge(c, a.pkgLabel(), display.BadgeOptions{Variant: display.BadgeAccent})
	}, func() {
		c.Key("demo/search")
		input.SearchField(c, &a.query, input.SearchFieldOptions{Placeholder: "搜索包名、组件名或说明"}).
			Grow(1).MaxWidth(t.Space(56))
	}, func() {
		c.Key("demo/tabs")
		choice.Segments(c, "视图", []string{"示例", "目录", "主题"}, &a.tab)
	}).Shrink(0)
}

// statusBar 汇总规模、当前位置与最近事件。事件来自 kit.Log：点控件就能看到。
func (a *App) statusBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Center).Children(func() {
		kit.Muted(c, fmt.Sprintf("%d 个包 · %d 条导出件 · %d 条可自动渲染", len(a.pkgs), len(entries), len(a.items))).FontSize(t.Rem(0.8))
		kit.Muted(c, fmt.Sprintf("%d 条未渲染", len(a.broken))).FontSize(t.Rem(0.8))
		kit.Muted(c, a.themeLabel()).FontSize(t.Rem(0.8))
		if sound.Enabled() {
			kit.Muted(c, "音效开").FontSize(t.Rem(0.8))
		}
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Justify(ui.End).Children(func() {
			kit.Muted(c, a.lastNote()).FontSize(t.Rem(0.8))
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
