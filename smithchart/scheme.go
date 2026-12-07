package smithchart

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A scheme is a whole printed look a chart can be asked to wear: the four colour
// sets a chart is drawn with when the point of drawing it is a paper, a slide or a
// black-and-white copy, rather than the window it happens to be standing in. Each
// one says the same five things - the impedance line, the admittance one held as
// the other reading, the standing-wave ring, the equal-Q arcs, and the marks
// between them - and tells them apart twice over, by colour and by line, so a chart
// read in monotone, by a colour-blind eye, or shrunk into a figure caption is still
// the same chart.
//
// A scheme names no more than that. The face, the rim, the figures and the scales
// keep coming from the theme, because a printed chart's grid is a light gray on
// paper and a light gray on a dark window is nothing at all; the strength each
// curve is painted at is the chart's rule rather than each scheme's, so that the
// four of them are four sets of hues and not four ways of getting the hierarchy
// wrong.
type Scheme uint8

const (
	// SchemeInstrument is the instrument's own screen: deep blue for the
	// measurement, brick red for the admittance read off the same disk, and a
	// gold mark to look for.
	SchemeInstrument Scheme = iota + 1
	// SchemeBalanced is the one a slide wants: hues far enough apart to be told
	// across a room, none of them shouting.
	SchemeBalanced
	// SchemeAcademic is a journal figure: near-black ink for the line the paper
	// argues for, everything else quiet behind it.
	SchemeAcademic
	// SchemeMono is what survives a photocopier: four grays, and the hierarchy
	// carried entirely by the lines - solid, long-dashed, dashed, dotted.
	SchemeMono
)

// Schemes is every scheme the chart carries, in the order a caller should offer
// them: boldest colour to none at all.
func Schemes() []Scheme {
	return []Scheme{SchemeInstrument, SchemeBalanced, SchemeAcademic, SchemeMono}
}

// schemeLook is one scheme's five inks at full strength, and the two line styles
// that say what colour alone cannot: how the second net recedes, and how the equal-Q
// arcs are broken.
type schemeLook struct {
	z, y, vswr, quality, mark s.Color
	admit, qualityStyle       Style
}

// schemes are the four tables, in the order Schemes says them. A scheme that is
// not in here is answered with the theme's own look rather than with a panic: an
// index saved by a window outlives the build that wrote it, and a chart drawn in
// yesterday's colours is a chart nobody has to explain.
var schemes = map[Scheme]schemeLook{
	SchemeInstrument: {
		z: s.Hex("#204099"), y: s.Hex("#C42828"), vswr: s.Hex("#707070"),
		quality: s.Hex("#559955"), mark: s.Hex("#F5B800"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeBalanced: {
		z: s.Hex("#1F78B4"), y: s.Hex("#E67E22"), vswr: s.Hex("#888888"),
		quality: s.Hex("#884499"), mark: s.Hex("#F5B800"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeAcademic: {
		z: s.Hex("#222222"), y: s.Hex("#3366AA"), vswr: s.Hex("#999999"),
		quality: s.Hex("#774488"), mark: s.Hex("#CC7722"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeMono: {
		// Four grays and no hue to fall back on, so the lines do the whole of the
		// work: the admittance net is both the finest and the most broken thing on
		// the disk, which is what asks to be read last.
		z: s.Hex("#222222"), y: s.Hex("#444444"), vswr: s.Hex("#777777"),
		quality: s.Hex("#999999"), mark: s.Hex("#111111"),
		admit: StyleLongDash, qualityStyle: StyleDotted,
	},
}

// schemeGrid are the shares a scheme's ink is let down to when it is painted as a
// grid rather than as a measurement: the same hue the eye is meant to follow, at
// the strength a hundred curves can be laid at without becoming a shading. The
// data lines are painted at none of these - a scheme's whole point is that the
// sweep on the disk is the strongest line on it.
const (
	schemeRing    = .60
	schemeAxis    = .45
	schemeFine    = .78
	schemeAdmit   = .55
	schemeVSWR    = .45
	schemeQuality = .50
	// schemeWeight is the second net's stroke against the impedance net's: a quarter
	// finer, which is the ratio a printed chart's two nets are drawn at, and the
	// reason its colour is allowed to be as strong as it is.
	schemeWeight = float32(0.8)
	// schemeTrace is the sweep's own width - a main line, and thicker than the grid
	// it is read against, whatever scheme it is read in.
	schemeTrace = float32(1.6)
)

// Palette is the scheme as the chart's look, drawn on the face the theme gives it.
//
// Two rules do the work, and both are the chart's to keep rather than the page's to
// patch afterwards:
//
//   - The strength comes from the level. A scheme's ink is painted at full weight
//     for what the reader came to look at (the sweep, its marks, the figures of the
//     reading) and mixed back into the face for what it is looked against - the
//     impedance grid, the dense net under it, the reference rings - so the grid sits
//     in the band a printed chart's is in instead of competing with the line over it.
//   - The lightness comes from the theme. Deep inks are what paper is drawn on; laid
//     unchanged on a dark face they are the same hue as it, so on a dark theme every
//     ink is first pushed toward the theme's own text colour. The hue, and so the
//     difference between the four schemes, survives; only the strength it is read at
//     changes.
//
// What the scheme says nothing about - the disk, the edge, the rim's scale and
// figures, the standing wave - is left for the theme to fill, the way any partial
// palette is. A scheme this package does not carry answers as DefaultPalette's own
// look, which is the chart with no scheme asked for.
// 接收者不叫 s：本文件用 s 作为 style 包的别名（全仓惯例），一个叫 s 的接收者会在
// 方法体里把样式包遮掉，于是 ink 闭包的 s.Color 指的是 Scheme 的字段而不是颜色类型。
func (sch Scheme) Palette(t *ui.Theme) Palette {
	d := DefaultPalette(t)
	look, ok := schemes[sch]
	if !ok {
		return d
	}
	ink := func(c s.Color) s.Color { return liftedOnDark(c, t) }
	z, face := ink(look.z), d.Disk
	return Palette{
		Ring:       z.Mix(face, schemeRing),
		Axis:       z.Mix(face, schemeAxis),
		Fine:       z.Mix(face, schemeFine),
		Admittance: ink(look.y).Mix(face, schemeAdmit),
		VSWR:       ink(look.vswr).Mix(face, schemeVSWR),
		Quality:    ink(look.quality).Mix(face, schemeQuality),
		Trace:      z,
		Mark:       ink(look.mark),
		Readout:    z,

		AdmittanceWidth: d.RingWidth * schemeWeight,
		TraceWidth:      schemeTrace,
		AdmittanceStyle: look.admit,
		VSWRStyle:       StyleDashed,
		QualityStyle:    look.qualityStyle,
	}
}

// liftedOnDark is a scheme's ink as it reads on this theme's face: turned toward
// the text colour when the face is dark enough to swallow it, and left the colour
// the scheme named when the chart is drawn on paper's equivalent. The threshold is
// the one the design system's own theme calls dark, so a chart and the window
// around it agree about which window they are in.
func liftedOnDark(c s.Color, t *ui.Theme) s.Color {
	if t == nil || relativeLuminance(t.Surface) >= .35 {
		return c
	}
	return c.Mix(t.Text, .45)
}

// relativeLuminance is the colour's linearized sRGB luminance, which is what
// calling a face light or dark has to be judged by: the mean of the three channels
// says a saturated blue is bright and a pale yellow is dark, and both readings lose
// the chart they were meant to keep legible.
func relativeLuminance(c s.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= .04045 {
			return value / 12.92
		}
		return math.Pow((value+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}
