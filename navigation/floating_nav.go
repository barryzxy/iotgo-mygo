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

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end) FloatingNav is a pill nav sliding down past After.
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
	sel := ptrInt(active)
	root.Children(func() {
		ui.Show(func() bool { return st.Y() > o.After }, func() {
			pill := ui.Row().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)}),
				s.Enter(s.Y(-t.Space(4))), s.Exit(s.Y(-t.Space(4))),
				ui.Animate(&ui.Transition{Position: true, Colors: true, Animation: ui.Snappy})).FocusGroup(ui.Horizontal).Label(label).Key("pill")
			id := pill.ID()
			pill.Children(func() {
				// The pill is built once per appearance, but which tab is active moves;
				// the run of buttons redraws from the active signal so the marker glides.
				ui.Dynamic(func() {
					cur := sel.Get()
					for i, l := range links {
						b := kit.Press(ui.ButtonBase().Label(l).Key(i).Style(s.Radius(999)).Checked(i == cur))
						b.Children(func() {
							stack(i == cur, func() ui.Element {
								return ui.Box().Style(s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12))).Style(glide(id))
							}, func() ui.Element {
								return ui.Box().Style(s.Padding(theme.InsetBar.Pad())).Children(func() { ui.Text(l).Style(s.SingleLine(true)) })
							})
						})
						kit.Click(b, sound.Tap, func() {
							if i != sel.Peek() {
								sel.Set(i)
								kit.Log("FloatingNav", "picked", "index", i)
							}
						})
					}
				})
			})
		})
	})
	kit.Settle(root, []float32{unit(st.Y() > o.After)}, func() []float32 { return []float32{unit(st.Y() > o.After)} })
	return root
}
