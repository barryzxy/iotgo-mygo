package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// ScrollProgressOptions tunes the bar size and its two colors.
type ScrollProgressOptions struct {
	// Height is the track thickness; zero uses one spacing unit.
	Height float32
	// Radius rounds both the track and the fill; zero keeps them square.
	Radius float32
	// Color is the fill tone; zero uses the accent token.
	Color ui.Color
	// TrackColor is the unfilled tone; zero uses the border token.
	TrackColor ui.Color
	// Stiffness, Damping, Mass tune the smoothing spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// ScrollProgress is a bar that fills as state scrolls down. It keeps a
// progress role, label and value range for assistive tech, and springs the
// fill toward the true position so wheel ticks glide rather than jump.
func ScrollProgress(c *ui.Context, label string, state *ui.ScrollState, o ScrollProgressOptions) ui.Element {
	if label == "" || state == nil {
		panic("motion: ScrollProgress needs a label and a scroll state")
	}
	var f float32
	if state.MaxY > 0 {
		f = min(max(state.Y/state.MaxY, 0), 1)
	}
	t := c.Theme()
	if o.Height <= 0 {
		o.Height = t.Space(1)
	}
	bar := pickColor(o.Color, t.Accent)
	track := pickColor(o.TrackColor, t.Border)

	root := ui.Box(c).FillWidth().Height(o.Height).Radius(o.Radius).Background(track).Clip().
		Role(ui.RoleProgress).Label(label).Range(0, 1, float64(f))
	kit.Settle(c, root, []float32{state.Y, state.MaxY}, func() []float32 { return []float32{state.Y, state.MaxY} })

	p := f
	if !still(c) {
		p = clamp32(root.Spring("crychic.scrollprogress", f, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 280),
			Damping:   orFloat(o.Damping, 24),
			Mass:      orFloat(o.Mass, 0.5),
		}), 0, 1)
	}
	return root.Children(func() {
		ui.Box(c).Absolute().Top(0).Bottom(0).Start(0).Radius(o.Radius).
			Background(bar).WidthPercent(100 * p)
	})
}
