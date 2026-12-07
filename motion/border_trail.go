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
//
// Colors default to theme tokens rather than fixed hex, so the trail reads as
// ink on a light card and light on a dark one, no override needed.
func BorderTrail(o BorderTrailOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: BorderTrail needs content")
	}
	t := c.Theme()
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

	root := ui.Box()
	// The comet only spins when motion is welcome; a frozen angle still
	// shows the gradient, so a reduce-motion host keeps a calm border.
	angle := float32(0)
	if !still() {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		angle = root.Loop("crychic.bordertrail", o.Duration, ui.Linear) * 360
		if o.Reverse {
			angle = -angle
		}
	}
	stops := []ui.GradientStop{
		{Color: s.Palette.Border, At: 0.0},
		{Color: s.Palette.Border, At: 0.72},
		{Color: trail, At: 0.86},
		{Color: peak, At: 0.96},
		{Color: s.Palette.Border, At: 1.0},
	}
	// TODO(mygo 1.0): .Clip is an attribute now: put s.Clip(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.ConicGradient{…}))
	// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Radius(o.Radius)).Style(s.BorderWidth(o.BorderWidth)).Style(ui.BorderGradient(ui.ConicGradient{Stops: stops, Angle: angle})).Style(s.Background(bg)).Style(s.Overflow(s.Clip))
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(o.Padding) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(o.Padding)).Children(content)
	})
	return root
}

// pickColor returns want unless it is the zero color, then the fallback.
func pickColor(want, fallback s.Color) s.Color {
	if want == (s.Color{}) {
		return fallback
	}
	return want
}
