package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorNav is section links that scroll to their sections below.
func AnchorNav(label string, sections []string, section func(i int)) ui.Element {
	c := ui.Current()
	if label == "" || len(sections) == 0 || section == nil {
		panic(fmt.Sprintf("navigation: AnchorNav %q needs sections and a section builder", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Gap(t.Space(2))).Label(label)
	st := ui.NewScrollState()
	jump := ui.NewSignal(-1)
	root.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1))).FocusGroup(ui.Horizontal).Children(func() {
			for i, name := range sections {
				b := kit.Press(ui.ButtonBase().Label(name).Key(i).Style(style.Padding(t.Space(1), t.Space(2)), style.Radius(999)))
				hot := wireHover(b)
				bg := func() style.Color {
					if hot.Get() {
						return style.Palette.Surface
					}
					return style.Palette.Surface.Alpha(0)
				}
				fg := func() style.Color {
					if hot.Get() {
						return style.Palette.Accent
					}
					return style.Palette.TextMuted
				}
				b.Style(style.Background(bg), style.TextColor(fg), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
					ui.Text(name).Style(style.SingleLine(true))
				})
				kit.Click(b, sound.Tap, func() { jump.Set(i) })
			}
		})
		tops := sectioned(st, sections, section)
		// Scroll once the click lands, after the sections have their layout; reset
		// the jump so the same section can be clicked again.
		ui.Watch(jump.Get, func(i, _ int) {
			if i < 0 {
				return
			}
			st.ScrollTo(0, min(tops()[i], st.MaxY()), ui.Smooth)
			kit.Log("AnchorNav", "jumped", "index", i)
			jump.Set(-1)
		})
	})
	return root
}
