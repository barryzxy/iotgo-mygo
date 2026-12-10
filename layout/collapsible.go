package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapsible folds content under a title; chevron turns.
func Collapsible(title string, open *bool, content func()) ui.Element {
	c := ui.Current()
	if open == nil {
		panic("layout: Collapsible needs open")
	}
	t := ui.Untrack(c.Theme)
	show := ui.NewSignal(*open)
	ui.Watch(show.Get, func(v, _ bool) { *open = v })
	root := ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: collapseSpring, Size: true}))
	return root.Children(func() {
		// The signal goes to the attribute itself: whether the header is open
		// is asked again as it changes, which a read of it here would answer
		// once and for all.
		// 头是 disclosure：辅助技术与测试按 RoleDisclosure 认它，光 Expanded
		// 不够——ButtonBase 默认仍是按钮角色。
		head := ui.ButtonBase().Role(ui.RoleDisclosure).Label(title).Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetRow.Pad()),
			s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover))).Expanded(show)
		head.Children(func() {
			chevron := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			turn := ui.AnimateTo(func() float32 { return -90 * unit(!show.Get()) }, ui.Snappy)
			chevron.Style(s.Rotate(func() float32 { return turn.Get() }))
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
		kit.Click(head, sound.Toggle, func() {
			show.Set(!show.Get())
			root.SetChanged()
			kit.Log("Collapsible", "toggled", "open", show.Get())
		})
		Collapse(show.Get, func() {
			ui.Divider()
			ui.Column().Style(s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2))).Children(content)
		})
	})
}
