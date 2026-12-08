package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BorderTrailOptions tunes the card and its orbiting comet.
type BorderTrailOptions struct {
	// Duration is one full loop of the comet around the border.
	Duration time.Duration
	// BorderWidth is the hairline thickness in DIPs.
	BorderWidth float32
	// Radius is the card's corner radius; zero follows the theme.
	Radius float32
	// Padding is the inner gap between border and content.
	Padding float32
	// TrailColor is the comet body; zero takes the theme border.
	TrailColor s.Color
	// PeakColor is the comet head; zero takes the theme text ink.
	PeakColor s.Color
	// Background is the card fill; zero takes the theme surface.
	Background s.Color
	// Reverse sends the comet counter-clockwise.
	Reverse bool
}

// BorderTrail wraps content in a card with one luminous comet gliding
// continuously around its hairline border.
func BorderTrail(o BorderTrailOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: BorderTrail needs content")
	}
	t := ui.Untrack(c.Theme)
	if o.Duration <= 0 {
		o.Duration = 4500 * time.Millisecond
	}
	if o.BorderWidth <= 0 {
		o.BorderWidth = 1.5
	}
	if o.Radius <= 0 {
		o.Radius = float32(t.Radius)
	}
	if o.Padding == 0 {
		o.Padding = 18
	}
	trail := pickColor(o.TrailColor, s.Palette.Border)
	peak := pickColor(o.PeakColor, s.Palette.Text)
	bg := pickColor(o.Background, s.Palette.Surface)

	spin := ui.Loop(o.Duration, ui.Linear)
	angle := func() float32 {
		if prefersStill() {
			return 0
		}
		a := spin.Get() * 360
		if o.Reverse {
			return -a
		}
		return a
	}
	stops := []ui.GradientStop{
		{Color: s.Palette.Border, At: 0.0},
		{Color: s.Palette.Border, At: 0.72},
		{Color: trail, At: 0.86},
		{Color: peak, At: 0.96},
		{Color: s.Palette.Border, At: 1.0},
	}
	root := ui.Box()
	root.Style(s.Radius(o.Radius), s.BorderWidth(o.BorderWidth), s.Dynamic(func() s.Attr {
		return ui.BorderGradient(ui.ConicGradient{Stops: stops, Angle: angle()})
	}), s.Background(bg), s.Overflow(s.Clip))
	return root.Children(func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(o.Padding)).Children(content)
	})
}
