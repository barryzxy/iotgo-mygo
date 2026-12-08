package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavItem is a destination's label and Lucide icon.
type NavItem struct{ Label, Icon string }

// items checks a component's items and active index.
func items(component, label string, list []NavItem, active *int) {
	if label == "" || len(list) == 0 || active == nil || !valid(*active, len(list)) {
		panic(fmt.Sprintf("navigation: %s needs a label, items and an active index", component))
	}
	for i, it := range list {
		if it.Label == "" {
			panic(fmt.Sprintf("navigation: %s item %d needs a label", component, i))
		}
		icon.Must(it.Icon)
	}
}

// navList lays out items under a sliding highlight. Selection lives in a signal
// mirroring the host *active; a ui.Dynamic re-runs the keyed rows when it changes,
// so the highlight glides and colors follow, instead of the old per-frame poll.
// narrow is a binding (0..1) so a collapsing host can fade the labels as it
// animates.
//
// root 是要挂 OnChange 的那个元素（SideNav/NavRail 返回的那个）：选中换了人就得
// SetChanged 通知宿主一声。指针回灌只到 *active 为止，宿主没有第二条路能知道你
// 换了内容——少了这一句，它只能每帧把 *active 读回来比对。
func navList(component string, root ui.Element, list []NavItem, active *int, narrow func() float32) {
	t := ui.Untrack(ui.Current().Theme)
	id := root.ID()
	sel := ptrInt(active)
	ui.Dynamic(func() {
		shown := sel.Get()
		for i, it := range list {
			selected := i == shown
			fg := s.Palette.TextMuted
			if selected {
				fg = s.Palette.Accent
			}
			b := kit.Press(ui.ButtonBase().Label(it.Label).Style(s.Width(s.Fill), s.Radius(t.Radius),
				s.Background(s.Palette.SurfaceHover.Alpha(0)), s.TextColor(fg),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Checked(selected)).Key(i)
			if narrow() > 0.5 {
				b.Tooltip(it.Label)
			}
			b.Children(func() {
				stack(selected, func() ui.Element {
					return ui.Box().Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Style(glide(id))
				}, func() ui.Element {
					return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(it.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						ui.Text(it.Label).Style(s.SingleLine(true), s.Opacity(func() float32 { return 1 - narrow() }))
					})
				})
			})
			kit.Click(b, sound.Select, func() {
				if sel.Peek() != i {
					sel.Set(i)
					root.SetChanged()
					kit.Log(component, "picked", "index", i)
				}
			})
		}
	})
}
