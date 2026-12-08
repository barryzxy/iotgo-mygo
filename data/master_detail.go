package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MasterDetailOptions tune a MasterDetail.
type MasterDetailOptions struct {
	// Empty shows while nothing is chosen.
	Empty string
}

// MasterDetail lists items beside the chosen one's detail.
func MasterDetail(label string, items []string, chosen *int, detail func(i int), o MasterDetailOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || chosen == nil || detail == nil || *chosen < -1 || *chosen >= len(items) {
		panic(fmt.Sprintf("data: MasterDetail %q needs items, a choice or -1, and a detail", label))
	}
	unique("MasterDetail", label, items)
	def(&o.Empty, "Choose an item")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	// shown follows the choice either way: a click lands in the pointer, and a
	// choice the app made from the outside reaches the view a tick later.
	shown := host(chosen)
	return root.Children(func() {
		ui.Column().Style(s.Width(t.Space(56)), s.NoShrink(true), s.Padding(t.Space(1)), s.Gap(t.Space(0.5)), s.Background(s.Palette.Surface)).
			Role(ui.RoleList).FocusGroup(ui.Vertical).Children(func() {
			for i, it := range items {
				i, it := i, it
				on := func() bool { return shown.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(it).Style(s.Width(s.Fill), s.Justify(s.Start), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Checked(on)).Key(it)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.14), unit(on()))
				}, ui.Snappy).Get)).
					Children(func() { ui.Text(it).Style(s.SingleLine(true)) })
				b.OnClick(func() {
					if on() {
						return
					}
					shown.Set(i)
					sound.Play(sound.Select)
					kit.Log("MasterDetail", "chose", "index", i)
				})
			}
		})
		ui.Box().Style(s.Grow(1), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// The detail is made anew for the choice, and each batch enters as
			// it arrives: 1.0's view is assembled once, so the swap is a keyed
			// rebuild rather than a transition between two frozen panels.
			ui.DynamicOn(shown.Get, func(i int) {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), kit.Enter).Children(func() {
					if i < 0 {
						kit.Muted(o.Empty)
						return
					}
					detail(i)
				})
			})
		})
	})
}
