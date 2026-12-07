package navigation

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingNavOptions tune a FloatingNav.
type FloatingNavOptions struct {
	// After is how far down the pill appears.
	After float32
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// FloatingNav is a pill nav sliding down past After.
func FloatingNav(label string, links []string, active *int, st *ui.ScrollState, o FloatingNavOptions) ui.Element {
	c := ui.Current()
	tabs("FloatingNav", label, links, active)
	if st == nil || o.After < 0 || math.IsNaN(float64(o.After)) || math.IsInf(float64(o.After), 0) {
		panic(fmt.Sprintf("navigation: FloatingNav %q needs a scroll and a finite After", label))
	}
	t := c.Theme()
	if o.After == 0 {
		o.After = t.Space(40)
	}
	root := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center))
	shown, cur := st.Y > o.After, *active
	root.Children(func() {
		if !shown {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("pill")
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		pill := ui.Row().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Horizontal).Label(label).
			Transition(ui.ElementTransition{Enter: &ui.Motion{Y: -t.Space(4)}, Exit: &ui.Motion{Y: -t.Space(4)}})
		id := pill.ID()
		pill.Children(func() {
			for i, l := range links {
				c.Key(i)
				b := kit.Press(ui.ButtonBase().Label(l).Style(s.Radius(999)).Checked(i == cur))
				b.Children(func() {
					stack(i == cur, func() ui.Element {
						// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						return ui.Box().Style(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12))).Transition(glide(id))
					}, func() ui.Element {
						// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						return ui.Box().Style(s.Padding(theme.InsetBar.Pad())).Children(func() { ui.Text(l).Style(s.SingleLine(true)) })
					})
				})
				if kit.Clicked(b, sound.Tap) && i != *active {
					*active = i
					root.SetChanged()
					kit.Log("FloatingNav", "picked", "index", i)
				}
			}
		})
	})
	kit.Settle(root, []float32{unit(shown)}, func() []float32 { return []float32{unit(st.Y > o.After)} })
	return root
}
