package navigation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrilldownOptions 调整 Drilldown。
type DrilldownOptions struct {
	// Back 是返回上一级的行文案。
	Back string
}

// Drilldown 滑入子菜单；返回行可退出。
//
// 1.0 中 trail 与 choice 存在镜像调用方
// 指针的 signal。kit.Slide 按 trail 深度分页，点节点
// （会设 trail signal）重键页面并播放位移，
// 滑动条容器保持布局不动。Hover 用 s.Hover 而非
// 轮询 Hovered()。
func Drilldown(label string, list []Node, chosen *string, trail *[]string, o DrilldownOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || chosen == nil || trail == nil {
		panic(fmt.Sprintf("navigation: Drilldown %q needs nodes, a choice and a trail", label))
	}
	nodes("Drilldown", list)
	def(&o.Back, "Back")
	t := ui.Untrack(c.Theme)
	tr := ptrStringSlice(trail)
	sel := ptrString(chosen)
	root := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Label(label)
	tap := func(event string, depth int) {
		sound.Play(sound.Tap)
		kit.Log("Drilldown", event, "depth", depth)
	}
	return root.Children(func() {
		// 位移属 kit.Slide：clip 与移动页只建
		// 一次，trail 变时只重建内部页面。
		// ui.Dynamic 里整条会重建，clip 从未布局的页
		// 无从进入的祖先，故不会出现滑动。
		kit.Slide(func() int { return len(tr.Get()) }, func() {
			path := tr.Peek()
			level := list
			for _, name := range path {
				at := slices.IndexFunc(level, func(n Node) bool { return n.Label == name && n.Children != nil })
				if at < 0 {
					panic(fmt.Sprintf("navigation: Drilldown %q trail %v leads to no submenu", label, path))
				}
				level = level[at].Children
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
				if len(path) > 0 {
					up := kit.Press(ui.ButtonBase().Label(o.Back).Style(s.Width(s.Fill), s.Radius(t.Radius),
						s.Background(s.Palette.SurfaceHover.Alpha(0)),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Key("back")
					up.Children(func() {
						ui.Row().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.TextColor(s.Palette.Accent)).Children(func() {
							ui.Icon(icon.Must("chevron-left")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
							ui.Text(path[len(path)-1]).Style(s.FontWeight(s.Bold), s.SingleLine(true))
						})
					})
					up.OnClick(func() { tr.Set(path[:len(path)-1]); tap("up", len(path)-1) })
				}
				for _, n := range level {
					r := rowBase(n.Label).Key(n.Label)
					r.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(n.Label).Style(s.Grow(1), s.SingleLine(true))
							if n.Children != nil {
								ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					r.OnClick(func() {
						if n.Children != nil {
							tr.Set(append(slices.Clone(path), n.Label))
							tap("down", len(path)+1)
						} else {
							sel.Set(strings.Join(append(append([]string{}, path...), n.Label), "/"))
							tap("chose", len(path))
						}
					})
				}
			})
		})
	})
}
