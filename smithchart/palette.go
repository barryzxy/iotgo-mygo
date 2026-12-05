package smithchart

import (
	"github.com/egoist/mygo/ui"
)

// Palette is the chart's set of semantic colors and measures. Its defaults
// follow the window's theme, so a chart reads in either appearance; a caller
// that wants the look of a printed chart, or of an instrument's screen, passes
// its own.
type Palette struct {
	// Disk is the face of the chart and Edge the rim it stops at.
	Disk ui.Color
	Edge ui.Color
	// Ring is the grid's own line and Axis the real axis drawn over it,
	// where every resistance ring meets and no reactance is.
	Ring ui.Color
	Axis ui.Color
	// Tick is the rim's scale and Text the figures that name the rings.
	Tick  ui.Color
	Text  ui.Color
	Small ui.Color
	// Trace is a measurement's line and Mark the point on it. Readout is
	// what the pointer is asking for and VSWR the ring drawn through it.
	Trace   ui.Color
	Mark    ui.Color
	Readout ui.Color
	VSWR    ui.Color

	// Measures, in DIPs.
	RingWidth  float32
	EdgeWidth  float32
	TraceWidth float32
	MarkWidth  float32
	TickWidth  float32
	// TextSize numbers the rings and Small the rim's scale, whose figures
	// are the more crowded of the two.
	TextSize  float32
	SmallSize float32
	// Dot is how large a point's mark is across.
	Dot float32
}

// DefaultPalette takes the theme's colors and adds what a theme has no word
// for: the grid, the rim's scale, the ring drawn through a reading.
func DefaultPalette(t *ui.Theme) Palette {
	if t == nil {
		t = &ui.Theme{}
	}
	return Palette{
		Disk: t.Surface,
		Edge: t.Border,
		// A grid drawn as strongly as an outline would fight the line that
		// is the measurement, so the rings are let back into the face they
		// sit on.
		Ring: t.Border.Mix(t.Surface, 0.45),
		Axis: t.Border.Mix(t.Text, 0.35),
		Tick: t.TextMuted,
		Text: t.TextMuted,
		// The rim's figures are the more crowded of the two sets of numbers,
		// and give way to the ones that name the grid.
		Small:   t.TextMuted.Alpha(0.75),
		Trace:   t.Accent,
		Mark:    t.Accent,
		Readout: t.Text,
		VSWR:    t.Accent.Mix(t.Warning, 0.45),

		RingWidth:  1,
		EdgeWidth:  1.5,
		TraceWidth: 2,
		MarkWidth:  1.5,
		TickWidth:  1,
		TextSize:   11,
		SmallSize:  9,
		Dot:        4,
	}
}

// TraceColor is the color a trace without one of its own is drawn in. The
// chart asks for no set of series colors of its own: the theme's accents,
// mixed, are what a second and third line can be told apart by.
func (p Palette) TraceColor(i int) ui.Color {
	set := []ui.Color{p.Trace, p.VSWR, p.Mark.Mix(p.VSWR, 0.5), p.Readout}
	return set[i%len(set)]
}
