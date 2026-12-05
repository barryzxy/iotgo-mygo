package motion

import (
	"time"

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
	TrailColor ui.Color
	// PeakColor is the comet head; zero takes the theme text ink.
	PeakColor ui.Color
	// Background is the card fill; zero takes the theme surface.
	Background ui.Color
	// Reverse sends the comet counter-clockwise.
	Reverse bool
}

// BorderTrail wraps content in a card with one luminous comet gliding
// continuously around its hairline border.
//
// Colors default to theme tokens rather than fixed hex, so the trail reads as
// ink on a light card and light on a dark one, no override needed.
func BorderTrail(c *ui.Context, o BorderTrailOptions, content func()) ui.Element {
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
	trail := pickColor(o.TrailColor, t.Border)
	peak := pickColor(o.PeakColor, t.Text)
	bg := pickColor(o.Background, t.Surface)

	root := ui.Box(c)
	// The comet only spins when motion is welcome; a frozen angle still
	// shows the gradient, so a reduce-motion host keeps a calm border.
	angle := float32(0)
	if !still(c) {
		angle = root.Loop("crychic.bordertrail", o.Duration, ui.Linear) * 360
		if o.Reverse {
			angle = -angle
		}
	}
	stops := []ui.GradientStop{
		{Color: t.Border, At: 0.0},
		{Color: t.Border, At: 0.72},
		{Color: trail, At: 0.86},
		{Color: peak, At: 0.96},
		{Color: t.Border, At: 1.0},
	}
	root.Radius(o.Radius).BorderWidth(o.BorderWidth).
		BorderConicGradient(ui.ConicGradient{Stops: stops, Angle: angle}).
		Background(bg).Clip()
	root.Children(func() {
		ui.Column(c).WidthPercent(100).Padding(o.Padding).Children(content)
	})
	return root
}

// pickColor returns want unless it is the zero color, then the fallback.
func pickColor(want, fallback ui.Color) ui.Color {
	if want == (ui.Color{}) {
		return fallback
	}
	return want
}
