package smithchart

import (
	"github.com/egoist/mygo/ui"
)

// Palette is the chart's set of semantic colors and measures. Its defaults
// follow the window's theme, so a chart reads in either appearance; a caller
// that wants the look of a printed chart, or of an instrument's screen, passes
// its own.
//
// A palette may name as little as one thing. A colour left at none - which is
// how a zero ui.Color reads, its alpha being zero - is said as the theme's, so
// that handing a chart {Ring: red} colours its grid rather than blanking the
// face it is drawn on.
type Palette struct {
	// Disk is the face of the chart and Edge the rim it stops at.
	Disk ui.Color
	Edge ui.Color
	// Ring is the grid's own line and Axis the real axis drawn over it,
	// where every resistance ring meets and no reactance is.
	Ring ui.Color
	Axis ui.Color
	// Fine is the dense net drawn under the named grid, paler than it so
	// that a measurement laid over either is still the stronger line.
	Fine ui.Color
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
	// Admittance is the second net's line: the conductance and susceptance
	// rings drawn over the impedance ones, which a printed chart carries in
	// a colour of its own so the two can be told where they cross. It is the
	// only thing that tells the two nets apart - both families are stroked at
	// RingWidth, since a chart whose second net were bolder would read as the
	// one the caller meant to show.
	Admittance ui.Color
	// Quality is the arcs of equal Q, and Wave the standing wave laid along
	// the axis. Both are read against the grid rather than for its sake, so
	// neither is as strong as the line a measurement is drawn with.
	Quality ui.Color
	Wave    ui.Color

	// Measures, in DIPs.
	RingWidth  float32
	EdgeWidth  float32
	TraceWidth float32
	MarkWidth  float32
	TickWidth  float32
	FineWidth  float32
	// TextSize numbers the rings and Small the rim's scale, whose figures
	// are the more crowded of the two.
	TextSize  float32
	SmallSize float32
	// Dot is how large a point's mark is across.
	Dot float32
	// RimTick and RimTickMajor are how far the rim's marks reach past the
	// edge, the numbered ones further than the ones between.
	RimTick      float32
	RimTickMajor float32
	// RimReach is how far the first column of the rim's numbers is written
	// past the edge, in the size those numbers are written at, and RimGap the
	// least room left between one column and the next. The three columns are
	// the wavelengths toward the generator, those toward the load, and the
	// angle of the reflection coefficient, stacked that way as a printed chart
	// stacks them; wider than the gap they are given, a column's own figures
	// are what pushes the next one out, since these numbers are written
	// upright and pass the short circuit all along one line.
	RimReach float32
	RimGap   float32
	// WaveReach is how far the standing wave reaches off the axis, as a share
	// of the disk's radius, at its tallest crest. The envelope is the whole
	// of a line's voltage between its node and its antinode, so this is the
	// room it is given rather than a size it has to fit.
	WaveReach float32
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
		// The dense net is let further back into the face than the grid drawn
		// over it, which is what keeps a hundred lines from reading as one
		// shading.
		Fine: t.Border.Mix(t.Surface, 0.72),
		Tick: t.TextMuted,
		Text: t.TextMuted,
		// The rim's figures are the more crowded of the two sets of numbers,
		// and give way to the ones that name the grid.
		Small:   t.TextMuted.Alpha(0.75),
		Trace:   t.Accent,
		Mark:    t.Accent,
		Readout: t.Text,
		VSWR:    t.Accent.Mix(t.Warning, 0.45),
		// The second net is kept off the accent so a chart that shows both
		// has two colours to tell apart rather than one in two strengths.
		Admittance: t.Success.Mix(t.Surface, 0.35),
		Quality:    t.Warning.Mix(t.Border, 0.4),
		// The standing wave is the reflection's own doing rather than the grid's,
		// so it is kept off the amber of the Q arcs and off the accent a sweep is
		// drawn with: the danger colour turned a little toward the accent is the
		// rose a printed chart's voltage shading is read as, and it stays a rose
		// in either appearance instead of going gray under the dark face.
		Wave: t.Danger.Mix(t.Accent, 0.22),

		RingWidth:    1,
		EdgeWidth:    1.5,
		TraceWidth:   2,
		MarkWidth:    1.5,
		TickWidth:    1,
		FineWidth:    0.75,
		TextSize:     11,
		SmallSize:    9,
		Dot:          4,
		RimTick:      3,
		RimTickMajor: 6,
		RimReach:     1.3,
		RimGap:       0.7,
		WaveReach:    0.3,
	}
}

// filled is this palette with what it says nothing about taken from d: the
// measures at zero, and the colours with no alpha in them. A caller that
// brought a look of its own still expects the rim to be graduated and the
// dense net to be drawn, and a chart drawn onto an invisible face is a chart
// nobody can read - which is why an unset measure or colour is said as the
// default's. A colour painted on purpose is never at zero alpha, so a caller
// that wants a faint line keeps the one it asked for.
func (p Palette) filled(d Palette) Palette {
	p.RingWidth = orDefault(p.RingWidth, d.RingWidth)
	p.EdgeWidth = orDefault(p.EdgeWidth, d.EdgeWidth)
	p.TraceWidth = orDefault(p.TraceWidth, d.TraceWidth)
	p.MarkWidth = orDefault(p.MarkWidth, d.MarkWidth)
	p.TickWidth = orDefault(p.TickWidth, d.TickWidth)
	p.FineWidth = orDefault(p.FineWidth, d.FineWidth)
	p.TextSize = orDefault(p.TextSize, d.TextSize)
	p.SmallSize = orDefault(p.SmallSize, d.SmallSize)
	p.Dot = orDefault(p.Dot, d.Dot)
	p.RimTick = orDefault(p.RimTick, d.RimTick)
	p.RimTickMajor = orDefault(p.RimTickMajor, d.RimTickMajor)
	p.RimReach = orDefault(p.RimReach, d.RimReach)
	p.RimGap = orDefault(p.RimGap, d.RimGap)
	p.WaveReach = orDefault(p.WaveReach, d.WaveReach)
	p.Disk = orColor(p.Disk, d.Disk)
	p.Edge = orColor(p.Edge, d.Edge)
	p.Ring = orColor(p.Ring, d.Ring)
	p.Axis = orColor(p.Axis, d.Axis)
	p.Fine = orColor(p.Fine, d.Fine)
	p.Tick = orColor(p.Tick, d.Tick)
	p.Text = orColor(p.Text, d.Text)
	p.Small = orColor(p.Small, d.Small)
	p.Trace = orColor(p.Trace, d.Trace)
	p.Mark = orColor(p.Mark, d.Mark)
	p.Readout = orColor(p.Readout, d.Readout)
	p.VSWR = orColor(p.VSWR, d.VSWR)
	p.Admittance = orColor(p.Admittance, d.Admittance)
	p.Quality = orColor(p.Quality, d.Quality)
	p.Wave = orColor(p.Wave, d.Wave)
	return p
}

func orDefault(v, d float32) float32 {
	if v == 0 {
		return d
	}
	return v
}

// orColor is a colour nobody said, told as the default's. Having no alpha at all
// is how a ui.Color reads before anyone writes it, and the only ink a chart is
// ever asked to lay has some, so the two are not confused.
func orColor(v, d ui.Color) ui.Color {
	if v.A == 0 {
		return d
	}
	return v
}

// TraceColor is the color a trace without one of its own is drawn in. The
// chart asks for no set of series colors of its own: the theme's accents,
// mixed, are what a second and third line can be told apart by.
func (p Palette) TraceColor(i int) ui.Color {
	set := []ui.Color{p.Trace, p.VSWR, p.Mark.Mix(p.VSWR, 0.5), p.Readout}
	return set[i%len(set)]
}
