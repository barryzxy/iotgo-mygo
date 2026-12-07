package smithchart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// schemePalette is a scheme as the chart draws it: filled from the theme's own look,
// which is the way a scheme that names five roles keeps the disk, the rim and the
// figures of the window it stands in. The theme itself is not handed out - a Palette
// is made of values, while the theme a build was given belongs to the frame.
func schemePalette(t *testing.T, s Scheme, dark bool) Palette {
	t.Helper()
	var got Palette
	tt := ui.NewTester(func(c *ui.Context) {
		got = s.Palette(c.Theme()).Drawn(c.Theme())
	}, 40, 40)
	tt.Frame()
	tt.SetDark(dark)
	tt.Frame()
	if got.Disk.A == 0 {
		t.Fatal("the tester's theme has no face to read a scheme against")
	}
	return got
}

// A scheme is five roles and nothing else: it colours the line the reader came for,
// the second net held as the other reading, the reference rings and the marks, and
// leaves the face, the rim and the figures to the theme - which is what lets the same
// scheme be offered in either appearance without a window inheriting a print's white
// disk under a dark one.
func TestASchemeNamesItsFiveRolesAndLeavesTheFaceAlone(t *testing.T) {
	plain := schemePalette(t, Scheme(0), false)
	for _, s := range Schemes() {
		got := schemePalette(t, s, false)
		for _, w := range []struct {
			what string
			got  s.Color
			want s.Color
		}{
			{"the disk's face", got.Disk, plain.Disk},
			{"the edge", got.Edge, plain.Edge},
			{"the rim's scale", got.Tick, plain.Tick},
			{"the ring figures", got.Text, plain.Text},
			{"the rim's figures", got.Small, plain.Small},
			{"the standing wave", got.Wave, plain.Wave},
		} {
			if w.got != w.want {
				t.Errorf("%v colours %s as %v, want the theme's %v", s, w.what, w.got, w.want)
			}
		}
		if got.Trace.A == 0 || got.Admittance.A == 0 || got.VSWR.A == 0 ||
			got.Quality.A == 0 || got.Mark.A == 0 {
			t.Errorf("%v left a role without ink: %+v", s, got)
		}
		// The second net is the one asked to recede, which is the promise the four
		// schemes are offered on: finer than the net the reading was taken on.
		if got.AdmittanceWidth >= got.RingWidth {
			t.Errorf("%v strokes the second net %v against the first at %v, want it finer",
				s, got.AdmittanceWidth, got.RingWidth)
		}
		// The grid is the measurement's own hue let back into the face, not a sixth
		// colour: a chart whose grid were as strong as its sweep is a chart whose
		// sweep is one line among a hundred.
		if got.Ring == got.Trace {
			t.Errorf("%v draws its grid as strongly as the measurement over it", s)
		}
		if got.VSWRStyle != StyleDashed {
			t.Errorf("%v strokes the standing-wave ring %v, want the reference line's own", s, got.VSWRStyle)
		}
	}
	// The two styles each scheme is named for, since colour is what a monotone copy
	// is left without and the line is all it has to read the hierarchy off.
	for _, tc := range []struct {
		s              Scheme
		admit, quality Style
	}{
		{SchemeInstrument, StyleSolid, StyleDashDot},
		{SchemeBalanced, StyleSolid, StyleDashDot},
		{SchemeAcademic, StyleSolid, StyleDashDot},
		{SchemeMono, StyleLongDash, StyleDotted},
	} {
		got := schemePalette(t, tc.s, false)
		if got.AdmittanceStyle != tc.admit || got.QualityStyle != tc.quality {
			t.Errorf("%v lays its second net %v and its Q arcs %v, want %v and %v",
				tc.s, got.AdmittanceStyle, got.QualityStyle, tc.admit, tc.quality)
		}
	}
	// And a scheme this package does not carry is the chart with no scheme asked for,
	// rather than a panic in the middle of a window that kept an old index.
	if got := schemePalette(t, Scheme(99), false); got != plain {
		t.Errorf("an unknown scheme reached the chart as %+v, want the theme's own %+v", got, plain)
	}
}

// The deepest inks of the four schemes are what paper holds: #204099 and #222222
// against a near-black face are the same hue, and a chart whose main line cannot be
// found is a chart nobody reads. The hue survives; only the strength it is painted at
// changes with the window.
func TestASchemeReadsOnADarkFace(t *testing.T) {
	for _, s := range Schemes() {
		light, dark := schemePalette(t, s, false), schemePalette(t, s, true)
		if relativeLuminance(dark.Trace) <= relativeLuminance(light.Trace) {
			t.Errorf("%v's line on a dark face is %v, no lighter than the %v a printed chart is drawn with",
				s, dark.Trace, light.Trace)
		}
		if dark.Trace == dark.Disk || dark.Admittance == dark.Disk {
			t.Errorf("%v on a dark face paints a line the colour of the disk: %+v", s, dark)
		}
		// Still the same scheme in either window: the second net stays finer than the
		// first, and the reference ring stays broken.
		if dark.AdmittanceWidth >= dark.RingWidth || dark.VSWRStyle != StyleDashed {
			t.Errorf("%v changes its lines rather than its lightness under a dark face: %+v", s, dark)
		}
	}
}

// The styles have to reach the pixels rather than only the struct: a broken line is
// the same curve with less ink on it, and a chart whose AdmittanceStyle or
// QualityStyle went unread would look styled in a test and plain in a window.
func TestStylesReachThePaintedLines(t *testing.T) {
	count := func(style Style) int {
		pal := flatPalette()
		pal.QualityStyle = style
		tt, _, _ := chartTester(320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff},
			Labels:  Labels{Quality: true},
		})
		return painted(tt.Image(), 0, 0, 320, 320, pal.Quality)
	}
	whole, dashed, dotted := count(StyleSolid), count(StyleDashDot), count(StyleDotted)
	if whole == 0 {
		t.Fatal("nothing drew the Q arcs at all, so no style has anything to break")
	}
	if dashed >= whole || dotted >= dashed {
		t.Errorf("solid, dash-dot and dotted arcs painted %d, %d and %d pixels, want each fainter than the last",
			whole, dashed, dotted)
	}
	// The second net's own two ways of receding, on one disk: a thinner stroke and a
	// broken one both lay less of the same ink than the impedance net does.
	nets := func(width float32, style Style) int {
		pal := flatPalette()
		pal.AdmittanceWidth = width
		pal.AdmittanceStyle = style
		tt, _, _ := chartTester(320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
		})
		return painted(tt.Image(), 0, 0, 320, 320, pal.Admittance)
	}
	full := nets(0, StyleSolid)
	if fine := nets(1, StyleSolid); fine >= full {
		t.Errorf("a second net stroked at 1 DIP painted %d pixels against %d at the first's width", fine, full)
	}
	if broken := nets(0, StyleDashed); broken >= full {
		t.Errorf("a second net broken along itself painted %d pixels against %d whole", broken, full)
	}
}
