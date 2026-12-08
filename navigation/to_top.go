package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToTopOptions tune a ToTop.
type ToTopOptions struct {
	// After is how far down the button appears.
	After float32
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end) ToTop appears past a scroll and scrolls st back up.
func ToTop(label string, st *ui.ScrollState, o ToTopOptions) (root, up ui.Element) {
	c := ui.Current()
	if label == "" || st == nil || o.After < 0 || math.IsNaN(float64(o.After)) || math.IsInf(float64(o.After), 0) {
		panic(fmt.Sprintf("navigation: ToTop %q needs a label, a scroll and a finite After", label))
	}
	t := c.Theme()
	if o.After == 0 {
		o.After = t.Space(60)
	}
	root = ui.Box()
	root.Children(func() {
		ui.Show(func() bool { return st.Y() > o.After }, func() {
			up = kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(10)), s.Height(t.Space(10)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.12)}),
				s.Enter(s.Opacity(0), s.Y(t.Space(4))), s.Exit(s.Opacity(0), s.Y(t.Space(4))),
				ui.Animate(&ui.Transition{Position: true, Colors: true, Animation: ui.Snappy}))).Key("up")
			up.Children(func() {
				ui.Icon(icon.Must("arrow-up")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			kit.Click(up, sound.Tap, func() {
				st.ScrollTo(st.X(), 0, ui.Smooth)
				kit.Log("ToTop", "scrolled up")
			})
		})
	})
	kit.Settle(root, []float32{unit(st.Y() > o.After)}, func() []float32 { return []float32{unit(st.Y() > o.After)} })
	return root, up
}
