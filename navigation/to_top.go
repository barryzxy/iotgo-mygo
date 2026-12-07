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

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ToTop appears past a scroll and scrolls st back up.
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
	shown := st.Y > o.After
	root.Children(func() {
		if !shown {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("up")
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		up = kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Size(t.Space(10), t.Space(10)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).
			Transition(ui.ElementTransition{Enter: &ui.Motion{Y: t.Space(4)}, Exit: &ui.Motion{Y: t.Space(4)}})
		up.Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 2, 8, 0, kit.Shade(0.12)).Children(func() {
			ui.Icon(icon.Must("arrow-up")).Size(theme.IconSizePx, theme.IconSizePx)
		})
		if kit.Clicked(up, sound.Tap) {
			st.ScrollTo(st.X, 0, ui.Smooth)
			kit.Log("ToTop", "scrolled up")
		}
	})
	kit.Settle(root, []float32{unit(shown)}, func() []float32 { return []float32{unit(st.Y > o.After)} })
	return root, up
}
