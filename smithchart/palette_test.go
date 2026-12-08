package smithchart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shownPalette is the chart's default at the theme a window is drawn with.
// DefaultPalette(nil) would do for the measures and nothing else: with no theme
// every colour in it is the zero one, and a test that fills a partial palette
// from it could not tell a kept colour from none at all.
func shownPalette(t *testing.T) Palette {
	t.Helper()
	var pal Palette
	tt := ui.NewTester(func() {
		pal = DefaultPalette(ui.Untrack(ui.Current().Theme))
	}, 40, 40)
	tt.Frame()
	if pal.Disk.A == 0 || pal.Text.A == 0 {
		t.Fatal("the tester's theme has no colours to fill a palette from")
	}
	return pal
}

// A caller who wants one thing recoloured asks for that one thing. Until the
// colours are filled the way the measures are, handing a chart a palette that
// names its two nets leaves the face, the rim, the figures and the trace at no
// colour at all - a chart with a coloured grid on an invisible disk.
func TestAPartialPaletteIsFilledFromTheDefault(t *testing.T) {
	d := shownPalette(t)
	got := Palette{Ring: s.Hex("#ff0000"), Admittance: s.Hex("#00ff00")}.filled(d)
	if !colorRGBA(got.Ring, 255, 0, 0, 255) || !colorRGBA(got.Admittance, 0, 255, 0, 255) {
		t.Errorf("the two colours that were said came back as %v and %v", got.Ring, got.Admittance)
	}
	for _, w := range []struct {
		what string
		got  s.Color
		want s.Color
	}{
		{"the disk's face", got.Disk, d.Disk},
		{"the edge", got.Edge, d.Edge},
		{"the axis", got.Axis, d.Axis},
		{"the dense net", got.Fine, d.Fine},
		{"the rim's scale", got.Tick, d.Tick},
		{"the ring figures", got.Text, d.Text},
		{"the rim's figures", got.Small, d.Small},
		{"a trace", got.Trace, d.Trace},
		{"a point", got.Mark, d.Mark},
		{"the reading", got.Readout, d.Readout},
		{"the standing wave ratio", got.VSWR, d.VSWR},
		{"the Q arcs", got.Quality, d.Quality},
		{"the standing wave", got.Wave, d.Wave},
	} {
		if w.got != w.want {
			t.Errorf("a palette that said nothing about %v paints it %v instead of %v", w.what, w.got, w.want)
		}
	}
	// A line style left at none is the role's own rather than a whole line, since the
	// standing-wave ring has always been drawn broken and a palette that named a colour
	// is not a palette that asked for a solid one.
	if got.VSWRStyle != d.VSWRStyle || got.AdmittanceStyle != d.AdmittanceStyle ||
		got.QualityStyle != d.QualityStyle {
		t.Errorf("a palette that said no style strokes them %v, %v and %v, want the defaults %v, %v and %v",
			got.VSWRStyle, got.AdmittanceStyle, got.QualityStyle, d.VSWRStyle, d.AdmittanceStyle, d.QualityStyle)
	}
	// A whole line is a style that was said, and saying it has to survive the filling
	// the same way a faint colour does.
	solid := Palette{VSWRStyle: StyleSolid, QualityStyle: StyleDotted}.filled(d)
	if solid.VSWRStyle != StyleSolid || solid.QualityStyle != StyleDotted {
		t.Errorf("the styles that were said came back as %v and %v", solid.VSWRStyle, solid.QualityStyle)
	}
	// A faint line is a thing a caller asks for, so an alpha short of full is a
	// colour that was said and must be kept.
	faint := Palette{Fine: d.Fine.Alpha(0.3)}.filled(d)
	if faint.Fine != d.Fine.Alpha(0.3) {
		t.Errorf("a dense net laid at 30 percent came back as %v", faint.Fine)
	}
}

// The filling has to reach the pixels, not only the struct: a chart drawn from a
// palette that named its nets still shows the face it is drawn onto and the
// figures that name it.
func TestAPartialPaletteStillDrawsAWholeChart(t *testing.T) {
	var theme Palette
	given := Palette{Ring: s.Hex("#ff0000"), Admittance: s.Hex("#00ff00")}
	tt := ui.NewTester(func() {
		theme = DefaultPalette(ui.Untrack(ui.Current().Theme))
		Chart(Props{
			Label:   "Feeder",
			Grid:    Grid{Density: DensityCoarse, Admittance: true, AdmittanceDensity: DensityCoarse},
			Labels:  Labels{Resistance: true, Reactance: true, Conductance: true},
			Points:  []Point{{Z: Z{R: 1, X: 1}, Name: "Load", VSWR: true}},
			Traces:  []Trace{{Points: []Z{{R: 2, X: 1}, {R: 0.5, X: -1}}}},
			Palette: &given,
		})
	}, 320, 320)
	tt.Frame()
	img := tt.Image()
	if n := painted(img, 0, 0, 320, 320, theme.Disk); n < 60000 {
		t.Errorf("a palette that named only its nets painted %d pixels of the face it is drawn on", n)
	}
	if n := painted(img, 0, 0, 320, 320, given.Ring); n == 0 {
		t.Error("the impedance net was not drawn in the colour it was given")
	}
	if n := painted(img, 0, 0, 320, 320, given.Admittance); n == 0 {
		t.Error("the admittance net was not drawn in the colour it was given")
	}
	// The theme's own grid colour is gone from where the net is drawn, which is
	// what a caller recolouring the chart expects: a net left partly in the
	// theme's ink would read as a third family of curves. Counted well inside the
	// edge because the soft pixels of that stroke are a blend of the rim's gray
	// over the face, and a blend of two grays is another of the chart's grays.
	if n := painted(img, 90, 90, 140, 140, theme.Ring); n != 0 {
		t.Errorf("%d pixels of the theme's grid outlived the colour that replaced it", n)
	}
	if n := painted(img, 0, 0, 320, 320, theme.Text); n == 0 {
		t.Error("the figures a partial palette said nothing about were not drawn at all")
	}
	quiet(t, tt)

}

// Both nets take RingWidth until a second stroke is asked for, which is what the two
// colours are offered on: a chart that named a colour and came out thinner as well
// would be a chart whose second stroke no caller chose. Saying AdmittanceWidth is how
// a printed chart lays the net it holds as the other reading - finer, so the sweep and
// the net it was measured on stay the lines a person reads.
func TestTheSecondNetKeepsTheStrokeItWasGiven(t *testing.T) {
	// The two nets are counted on two charts rather than off one picture, since
	// where they cross each other is one colour's pixels and not two.
	counts := func(width float32) (ring, adm int) {
		pal := flatPalette()
		pal.RingWidth = 1
		pal.AdmittanceWidth = width
		one, _, _ := chartTester(320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityCoarse},
		})
		ring = painted(one.Image(), 0, 0, 320, 320, pal.Ring)
		two, _, _ := chartTester(320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
		})
		adm = painted(two.Image(), 0, 0, 320, 320, pal.Admittance)
		return ring, adm
	}
	// Nothing said, and RingWidth strokes both nets alike - the look every chart drawn
	// before AdmittanceWidth existed is kept on.
	sameRing, sameAdm := counts(0)
	if sameAdm*95/100 > sameRing || sameAdm*105/100 < sameRing {
		t.Errorf("with no second stroke said the nets painted %d and %d pixels, want one stroke for both",
			sameRing, sameAdm)
	}
	fatRing, fatAdm := counts(4)
	if fatRing*95/100 > sameRing || fatRing*105/100 < sameRing {
		t.Errorf("a second net asked to be bold moved the first's pixels to %d from %d", fatRing, sameRing)
	}
	if fatAdm <= sameAdm*3/2 {
		t.Errorf("a second net asked for 4 DIP painted %d pixels against %d at one, so the width went unread",
			fatAdm, sameAdm)
	}
	// And half a DIP of its own is the second net's own: fewer of the same pixels,
	// while the impedance net stays exactly as wide as it was drawn without it.
	fineRing, fineAdm := counts(0.5)
	if fineRing*95/100 > sameRing || fineRing*105/100 < sameRing {
		t.Errorf("a second net given its own width moved the first's pixels to %d from %d", fineRing, sameRing)
	}
	if fineAdm >= sameAdm*3/4 {
		t.Errorf("the second net stroked at half a DIP still painted %d of the %d pixels it does at one",
			fineAdm, sameAdm)
	}
}

// A host that shows the chart's colours beside the chart holds only the partial
// palette it handed over, and has to show what the chart made of it. Drawn is that
// fill from the outside: nothing said is the theme's whole look, and what was said is
// kept - a line style included, since a legend that drew the standing-wave ring whole
// is a legend standing beside a chart it is not.
func TestADrawnPaletteIsTheOneTheChartPaints(t *testing.T) {
	var th *ui.Theme
	var d Palette
	tt := ui.NewTester(func() {
		theme := *ui.Untrack(ui.Current().Theme)
		th, d = &theme, DefaultPalette(&theme)
	}, 40, 40)
	tt.Frame()
	if d.Disk.A == 0 || d.Trace.A == 0 {
		t.Fatal("the tester's theme has no colours to draw with")
	}
	if got := (Palette{}).Drawn(th); got != d {
		t.Errorf("a palette that said nothing drew as %+v, want the theme's own %+v", got, d)
	}
	given := Palette{Ring: s.Hex("#ff0000"), QualityStyle: StyleDotted}.Drawn(th)
	if !colorRGBA(given.Ring, 255, 0, 0, 255) || given.QualityStyle != StyleDotted {
		t.Errorf("what the caller said did not reach the drawn look: %+v", given)
	}
	if given.Disk != d.Disk || given.VSWRStyle != d.VSWRStyle {
		t.Errorf("a drawn palette moved what nobody named: %+v against %+v", given, d)
	}
	quiet(t, tt)

}
