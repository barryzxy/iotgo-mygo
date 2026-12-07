package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollProgressOptions tunes the bar size and its two colors.
type ScrollProgressOptions struct {
	// Height is the track thickness; zero uses one spacing unit.
	Height float32
	// Radius rounds both the track and the fill; zero keeps them square.
	Radius float32
	// Color is the fill tone; zero uses the accent token.
	Color s.Color
	// TrackColor is the unfilled tone; zero uses the border token.
	TrackColor s.Color
	// Stiffness, Damping, Mass tune the smoothing spring.
	Stiffness float64
	Damping   float64
	Mass      float64
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ScrollProgress is a bar that fills as state scrolls down. It keeps a
// progress role, label and value range for assistive tech, and springs the
// fill toward the true position so wheel ticks glide rather than jump.
func ScrollProgress(label string, state *ui.ScrollState, o ScrollProgressOptions) ui.Element {
	c := ui.Current()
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
	bar := pickColor(o.Color, s.Palette.Accent)
	track := pickColor(o.TrackColor, s.Palette.Border)

	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(o.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(track) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(o.Radius), s.Background(track), s.Overflow(s.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, float64(f))
	kit.Settle(root, []float32{state.Y, state.MaxY}, func() []float32 { return []float32{state.Y, state.MaxY} })

	p := f
	if !still() {
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.Spring) or animate the element's style with ui.Animate(…)
		p = clamp32(root.Spring("crychic.scrollprogress", f, ui.SpringOptions{
			Stiffness: orFloat(o.Stiffness, 280),
			Damping:   orFloat(o.Damping, 24),
			Mass:      orFloat(o.Mass, 0.5),
		}), 0, 1)
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .Radius(o.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(bar) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .WidthPercent(100 * p) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Radius(o.Radius), s.Background(bar), s.Width(s.Percent(
			100*p)))
	})
}
