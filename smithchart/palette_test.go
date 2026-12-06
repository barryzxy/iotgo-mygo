package smithchart

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// shownPalette is the chart's default at the theme a window is drawn with.
// DefaultPalette(nil) would do for the measures and nothing else: with no theme
// every colour in it is the zero one, and a test that fills a partial palette
// from it could not tell a kept colour from none at all.
func shownPalette(t *testing.T) Palette {
	t.Helper()
	var pal Palette
	tt := ui.NewTester(func(c *ui.Context) {
		pal = DefaultPalette(c.Theme())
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
	got := Palette{Ring: ui.Hex("#ff0000"), Admittance: ui.Hex("#00ff00")}.filled(d)
	if got.Ring != (ui.Color{R: 255, A: 255}) || got.Admittance != (ui.Color{G: 255, A: 255}) {
		t.Errorf("the two colours that were said came back as %v and %v", got.Ring, got.Admittance)
	}
	for _, w := range []struct {
		what string
		got  ui.Color
		want ui.Color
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
	given := Palette{Ring: ui.Hex("#ff0000"), Admittance: ui.Hex("#00ff00")}
	tt := ui.NewTester(func(c *ui.Context) {
		theme = DefaultPalette(c.Theme())
		Chart(c, Props{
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
}

// Both nets take their weight from RingWidth, so colour is the only thing a
// caller has to tell them apart with - which is the promise the two colours are
// offered on. A second net with a stroke of its own would read as a second chart
// rather than as one chart held the other way.
func TestRingWidthStrokesBothNetsAlike(t *testing.T) {
	// The two nets are counted on two charts rather than off one picture, since
	// where they cross each other is one colour's pixels and not two.
	counts := func(width float32) (ring, adm int) {
		pal := flatPalette()
		pal.RingWidth = width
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
	thinRing, thinAdm := counts(1)
	if thinAdm*95/100 > thinRing || thinAdm*105/100 < thinRing {
		t.Errorf("at 1 DIP the nets painted %d and %d pixels, want one stroke for both", thinRing, thinAdm)
	}
	fatRing, fatAdm := counts(4)
	if fatRing <= thinRing*3/2 || fatAdm <= thinAdm*3/2 {
		t.Errorf("asking for 4 DIP left the nets at %d and %d pixels against %d and %d at 1, so one of them ignores RingWidth",
			fatRing, fatAdm, thinRing, thinAdm)
	}
	if fatAdm*90/100 > fatRing || fatAdm*110/100 < fatRing {
		t.Errorf("at 4 DIP the nets painted %d and %d pixels, want one stroke for both", fatRing, fatAdm)
	}
}
