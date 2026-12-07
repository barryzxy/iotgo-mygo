package smithchart

import (
	s "github.com/egoist/mygo/style"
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
	Disk s.Color
	Edge s.Color
	// Ring is the grid's own line and Axis the real axis drawn over it,
	// where every resistance ring meets and no reactance is.
	Ring s.Color
	Axis s.Color
	// Fine is the dense net drawn under the named grid, paler than it so
	// that a measurement laid over either is still the stronger line.
	Fine s.Color
	// Tick is the rim's scale and Text the figures that name the rings.
	Tick  s.Color
	Text  s.Color
	Small s.Color
	// Trace is a measurement's line and Mark the point on it. Readout is
	// what the pointer is asking for and VSWR the ring drawn through it.
	Trace   s.Color
	Mark    s.Color
	Readout s.Color
	VSWR    s.Color
	// Match is the path from a pinned load to the centre along a match network,
	// drawn over the grid so an operator can follow the constant-r and constant-g legs.
	Match s.Color
	// Admittance is the second net's line: the conductance and susceptance
	// rings drawn over the impedance ones, which a printed chart carries in
	// a colour of its own so the two can be told where they cross. It comes
	// with a width and a line style of its own for one reason: a chart that
	// lays two nets on one disk has to say which of them the reading was taken
	// on, and a printed chart says it by letting the other one recede - a finer
	// stroke, or a broken one, or both. Nothing stops it going the other way and
	// coming out bolder, which is a caller drawing a second chart rather than the
	// same one held the other way about.
	Admittance s.Color
	// Quality is the arcs of equal Q, and Wave the standing wave laid along
	// the axis. Both are read against the grid rather than for its sake, so
	// neither is as strong as the line a measurement is drawn with.
	Quality s.Color
	Wave    s.Color
	// The three styles are how a chart tells its reference curves apart where a
	// caller wants them told apart by line rather than by ink: the standing-wave
	// ring broken, the equal-Q arcs dash-and-dot, the second net broken and fine.
	// See Style.
	AdmittanceStyle Style
	VSWRStyle       Style
	QualityStyle    Style
	MatchStyle      Style

	// Measures, in DIPs.
	RingWidth  float32
	EdgeWidth  float32
	TraceWidth float32
	MarkWidth  float32
	TickWidth  float32
	FineWidth  float32
	// AdmittanceWidth is the second net's stroke. Left unsaid it is the impedance
	// net's own, which is what a chart whose caller named only a colour still is:
	// two nets one weight, told apart by ink alone.
	AdmittanceWidth float32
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

// Style is how one of the chart's lines is stroked: whole, or broken along
// itself. The zero value says nothing rather than solid, which is how a palette
// keeps its bargain about naming as little as one thing - a chart whose caller
// said nothing about line styles is drawn with the ones it has always had, the
// grid whole and the standing-wave ring broken.
//
// The broken styles are measured from the line's own width rather than in DIPs.
// That is what lets a chart shrunk to a corner of a window still show a broken
// line: a pattern fixed in DIPs is one a forty-DIP disk covers in three dashes,
// which reads as the solid line it was meant not to be.
type Style uint8

const (
	// StyleUnset is a line nobody styled, told as the role's own default.
	StyleUnset Style = iota
	// StyleSolid is the whole line: the grid, and the sweep laid over it.
	StyleSolid
	// StyleDashed is the reference line's style, a dash and a gap of one length
	// each - what the chart has always broken its standing-wave ring at.
	StyleDashed
	// StyleLongDash is the same broken line with the dash stretched, which is how
	// a printed chart lays a curve it wants read last rather than first.
	StyleLongDash
	// StyleDashDot is the alternate curve's own: a dash, a gap, a dot, a gap.
	StyleDashDot
	// StyleDotted is nothing but dots, the faintest line a chart can ask a stroke
	// to be, since a quarter of it is ink and the rest is the face showing through.
	StyleDotted
)

// apply gives the path this style's line. A whole line is left exactly as the
// caller drew it, caps included, so that styling nothing changes no pixel of a
// chart. The dotted pair are stroked with round caps because a dot is a dash of
// no length, which is only painted at all by a cap that is round.
func (s Style) apply(path *ui.Path, w float32) {
	switch s {
	case StyleDashed:
		path.Cap(ui.ButtCap).Dash(0, 3*w, 3*w)
	case StyleLongDash:
		path.Cap(ui.ButtCap).Dash(0, 6*w, 3*w)
	case StyleDashDot:
		path.Cap(ui.RoundCap).Dash(0, 5*w, 2.5*w, 0, 2.5*w)
	case StyleDotted:
		path.Cap(ui.RoundCap).Dash(0, 0, 2.5*w)
	}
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
		Wave:  t.Danger.Mix(t.Accent, 0.22),
		Match: t.Accent.Mix(t.Danger, 0.35),

		RingWidth:  1,
		EdgeWidth:  1.5,
		TraceWidth: 2,
		MarkWidth:  1.5,
		TickWidth:  1,
		FineWidth:  0.75,
		// The second net keeps the impedance net's stroke until a caller asks for a
		// finer one, and the standing wave's ring keeps the broken line it has always
		// been drawn with.
		AdmittanceStyle: StyleSolid,
		VSWRStyle:       StyleDashed,
		QualityStyle:    StyleSolid,
		MatchStyle:      StyleLongDash,
		AdmittanceWidth: 1,
		TextSize:        11,
		SmallSize:       9,
		Dot:             4,
		RimTick:         3,
		RimTickMajor:    6,
		RimReach:        1.3,
		RimGap:          0.7,
		WaveReach:       0.3,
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
	p.AdmittanceWidth = orDefault(p.AdmittanceWidth, orDefault(p.RingWidth, d.AdmittanceWidth))
	p.AdmittanceStyle = orStyle(p.AdmittanceStyle, d.AdmittanceStyle)
	p.VSWRStyle = orStyle(p.VSWRStyle, d.VSWRStyle)
	p.QualityStyle = orStyle(p.QualityStyle, d.QualityStyle)
	p.MatchStyle = orStyle(p.MatchStyle, d.MatchStyle)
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
	p.Match = orColor(p.Match, d.Match)
	return p
}

// Drawn is this palette as a chart is actually stroked with it: everything it says
// nothing about taken from the theme's own look, which is the fill Chart does before
// it paints a single line.
//
// It is public for the host that shows the chart's inks beside the chart - a legend,
// or a colour row offering to hand a colour back. Such a host has a partial palette
// of its own and no way to know what the chart made of it, and a legend painted from
// anything other than the palette the disk wears is a legend that can lie.
func (p Palette) Drawn(t *ui.Theme) Palette { return p.filled(DefaultPalette(t)) }

func orDefault(v, d float32) float32 {
	if v == 0 {
		return d
	}
	return v
}

// orStyle is a line style nobody said, told as the default's. Zero is how a Style
// reads before anyone writes it, and no style a chart is asked to draw is zero,
// which is what makes the two tellable apart.
func orStyle(v, d Style) Style {
	if v == StyleUnset {
		return d
	}
	return v
}

// orColor is a colour nobody said, told as the default's. Having no alpha at all
// is how a ui.Color reads before anyone writes it, and the only ink a chart is
// ever asked to lay has some, so the two are not confused.
func orColor(v, d s.Color) s.Color {
	if v.A == 0 {
		return d
	}
	return v
}

// TraceColor is the color a trace without one of its own is drawn in. The
// chart asks for no set of series colors of its own: the theme's accents,
// mixed, are what a second and third line can be told apart by.
func (p Palette) TraceColor(i int) s.Color {
	set := []s.Color{p.Trace, p.VSWR, p.Mark.Mix(p.VSWR, 0.5), p.Readout}
	return set[i%len(set)]
}
