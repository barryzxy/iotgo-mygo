package smithchart

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// flatPalette is a chart's look made of colors that mean nothing but
// themselves, so that a test can tell where a thing was painted from the
// color it was painted with. The lines are as wide as they are so that a
// pixel of one is that line's own color rather than the blend its rounding
// leaves behind, and the figures are as large as an app would draw them, so
// that a test can tell one glyph from nothing at all.
func flatPalette() Palette {
	return Palette{
		Disk:    ui.Hex("#002000"),
		Edge:    ui.Hex("#ffffff"),
		Ring:    ui.Hex("#00ff00"),
		Axis:    ui.Hex("#ff00ff"),
		Fine:    ui.Hex("#006060"),
		Tick:    ui.Hex("#00ffff"),
		Text:    ui.Hex("#ffff00"),
		Small:   ui.Hex("#8000ff"),
		Trace:   ui.Hex("#ff0000"),
		Mark:    ui.Hex("#ff8000"),
		Readout: ui.Hex("#00ff80"),
		VSWR:    ui.Hex("#0000ff"),
		// The second net, the Q arcs and the standing wave are each a color of
		// their own so a test can tell which of them painted a pixel. They are
		// colors no partial coverage of the ones above can come to, since a line
		// drawn half over paints a third of its own shade, and a test that read
		// that as the third feature would pass while nothing drew it.
		Admittance: ui.Hex("#0080ff"),
		Quality:    ui.Hex("#ff0080"),
		Wave:       ui.Hex("#ff60a0"),

		RingWidth:  2,
		EdgeWidth:  4,
		TraceWidth: 3,
		MarkWidth:  3,
		TickWidth:  2,
		FineWidth:  2,
		TextSize:   14,
		SmallSize:  12,
		Dot:        8,
	}
}

// chartTester shows a chart filling a box, with the palette a test can pick
// colors out of unless it brought one of its own, and hands back what the app
// was told to have been picked.
func chartTester(w, h int, props Props) (*ui.Tester, Palette, func() []Z) {
	pal := flatPalette()
	if props.Palette != nil {
		pal = *props.Palette
	} else {
		props.Palette = &pal
	}
	var got []Z
	props.OnPick = func(z Z) { got = append(got, z) }
	tt := ui.NewTester(func(c *ui.Context) { Chart(c, props) }, w, h)
	tt.Frame()
	return tt, pal, func() []Z { return got }
}

// The chart paints where its own mapping says a measurement is: the box is
// given up to a disk and not filled with a square of one, and a point stands
// at the reflection it carries rather than at the mirror of it.
func TestChartPaintsWhereItsMappingPutsIt(t *testing.T) {
	tt, pal, _ := chartTester(320, 320, Props{
		Points: []Point{{Z: Z{R: 2, X: 1}}},
	})
	img := tt.Image()

	// An impedance of 2 + j1 reflects 0.4 + j0.2, which a disk of radius
	// 160 centred in the box puts 224 across and 128 down: the chart's y
	// grows upward, as a printed chart's does, and a window's does not.
	if p := img.RGBAAt(224, 128); !isColor(p, pal.Mark) {
		t.Errorf("nothing of the point was painted at 224,128, only %v", p)
	}
	// And the inductance is above the axis, not below it.
	if p := img.RGBAAt(224, 192); isColor(p, pal.Mark) {
		t.Error("the point was mirrored under the axis it is above")
	}
	// The face is a disk: no more of the box than a circle of it holds, and
	// the corners are given up.
	if n := painted(img, 0, 0, 320, 320, pal.Disk); n < 60000 || n > 81000 {
		t.Errorf("the disk's face covers %d of the box's 102400 pixels", n)
	}
	for _, c := range [][2]int{{2, 2}, {317, 2}, {2, 317}, {317, 317}} {
		if p := img.RGBAAt(c[0], c[1]); isColor(p, pal.Disk) {
			t.Errorf("the box's corner at %v is the disk's own face", c)
		}
	}
	// The rim it stops at is drawn, or a measurement read at the edge has
	// nothing to be read against.
	if n := painted(img, 0, 0, 320, 320, pal.Edge); n < 500 {
		t.Errorf("the disk's edge gave %d pixels, want its own stroke", n)
	}
}

// The rim's scale is painted in the room the margin gives up, outside the
// edge it is numbered from: a mark on the chart's own face would be read as
// one of the grid's rings.
func TestRimScaleIsPaintedOutsideTheEdge(t *testing.T) {
	tt, pal, _ := chartTester(320, 320, Props{Labels: Labels{Rings: true}})
	img := tt.Image()
	// The disk a box this size leaves gives up each side enough room for the
	// scale's marks and their numbers, and the mark at the short circuit -
	// the left-hand edge of the chart, where the scale begins - is drawn out
	// from there with its number at the end of it. The strip looked at is the
	// box's own quarter: the band of marks and the column of numbers both fall
	// within it, and neither of them anywhere near the middle of the chart.
	if n := painted(img, 0, 140, 80, 40, pal.Tick); n == 0 {
		t.Error("the rim's scale left no mark outside the disk's edge")
	}
	if n := paintedBlend(img, 0, 140, 80, 40, pal.Small, ui.Color{R: 255, G: 255, B: 255, A: 255}); n == 0 {
		t.Error("the scale's number at the short circuit was not painted")
	}
	if n := painted(img, 100, 150, 120, 20, pal.Tick); n > 0 {
		t.Errorf("%d pixels of the scale's marks were painted on the chart itself", n)
	}
	if n := paintedBlend(img, 100, 150, 120, 20, pal.Small, pal.Disk); n > 0 {
		t.Errorf("%d pixels of the scale's numbers were painted on the chart itself", n)
	}
}

// Every column the rim can carry is written, and the room the chart asks its
// box for holds all three of them: a figure cut off at the edge of the box is
// one nobody can read, though it is still told, and one painted over the disk
// is read as part of the grid.
func TestEveryRimColumnIsWritten(t *testing.T) {
	one, pal, _ := chartTester(640, 640, Props{Labels: Labels{Rings: true}})
	plain := painted(one.Image(), 0, 0, 640, 640, pal.Small)
	tt, _, _ := chartTester(640, 640, Props{Labels: AllLabels()})
	img := tt.Image()
	// The two wavelength columns are numbered at fifty places apiece and the
	// degrees at thirty-six, so a whole graduated rim is written of far more
	// than the one column's worth of figures.
	if n := painted(img, 0, 0, 640, 640, pal.Small); n <= plain+plain/2 {
		t.Errorf("the graduated rim painted %d pixels of figures, one column painted %d", n, plain)
	}
	// None of them on the chart's own face, which is where the grid is read.
	if n := painted(img, 300, 300, 100, 40, pal.Small); n > 0 {
		t.Errorf("%d pixels of the rim's numbers were painted over the disk", n)
	}
	for _, edge := range [4][4]int{{0, 0, 640, 1}, {0, 639, 640, 1}, {0, 0, 1, 640}, {639, 0, 1, 640}} {
		if n := painted(img, edge[0], edge[1], edge[2], edge[3], pal.Small); n > 0 {
			t.Errorf("%d pixels of the rim's numbers were painted at the box's own edge", n)
		}
	}
}

// Half a turn is the admittance chart: the same disk, the same figures and the
// same readings, held the other way about. A point read at one place is
// painted through the centre from where a straight chart puts it, and the
// pointer finds it there - which is what a chart that turned its painting but
// not its reading would get wrong.
func TestATurnedChartPaintsItsReadingsThroughTheCentre(t *testing.T) {
	up := diskFor(ui.Rect{W: 400, H: 400}, 0)
	down := up.turned(math.Pi)
	if down.rot == up.rot {
		t.Fatal("turned left the disk where it was")
	}
	for _, g := range []Gamma{{Re: 1}, {Re: -1}, {Im: 1}, {Re: 0.4, Im: 0.2}} {
		x0, y0 := up.at(g)
		x1, y1 := down.at(g)
		if !nearly(float64(x0+x1), 2*float64(up.CX)) || !nearly(float64(y0+y1), 2*float64(up.CY)) {
			t.Errorf("%+v is painted at %v,%v rather than through the centre from %v,%v", g, x1, y1, x0, y0)
		}
		if back := down.gammaAt(x1, y1); !nearly(back.Re, g.Re) || !nearly(back.Im, g.Im) {
			t.Errorf("half a turn reads %+v back from its own painting as %+v", g, back)
		}
	}
	// The rim is graduated round the turn too, since it is read off the chart
	// rather than off the window it is painted in.
	for _, angle := range []float64{0, math.Pi / 3, math.Pi, -math.Pi / 2} {
		x0, y0 := down.out(angle, down.R)
		x1, y1 := down.at(Gamma{Re: math.Cos(angle), Im: math.Sin(angle)})
		if !nearly(float64(x0), float64(x1)) || !nearly(float64(y0), float64(y1)) {
			t.Errorf("the rim's mark at %+v stands %v,%v, its own edge %v,%v", angle, x0, y0, x1, y1)
		}
	}
}

// A quarter turn is the same mapping and not its mirror: it puts a place where
// turning the chart's plane by that angle does, and the pointer is read from
// the very same disk, so a measurement picked up on a turned chart is the one
// that was painted.
func TestPointerPicksThePlaceATurnedChartPaints(t *testing.T) {
	up := diskFor(ui.Rect{W: 400, H: 400}, 0)
	right := up.turned(math.Pi / 2)
	for _, g := range []Gamma{{Re: 1}, {Im: 1}, {Re: 0.4, Im: 0.2}} {
		// Turning the picture a quarter clockwise is the same picture as the
		// place itself turned a quarter the other way, which is the one way to
		// say it that catches a turn applied to only one half of the mapping.
		x0, y0 := up.at(Gamma{Re: g.Im, Im: -g.Re})
		x1, y1 := right.at(g)
		if !nearly(float64(x0), float64(x1)) || !nearly(float64(y0), float64(y1)) {
			t.Errorf("%+v on a quarter-turned chart is at %v,%v, not %v,%v", g, x1, y1, x0, y0)
		}
	}

	var view View
	tt, _, got := chartTester(320, 320, Props{View: &view, Rotate: 90, Label: "Feeder"})
	// The 2 + j1 a straight chart paints at 224,128 a quarter turn moves to
	// 192,224: it comes down from the top and in from the right.
	view.Show(Z{R: 2, X: 1})
	tt.Frame()
	tt.Move(192, 224)
	tt.Frame()
	if !view.Shown || math.Abs(view.Picked.R-2) > 0.01 || math.Abs(view.Picked.X-1) > 0.01 {
		t.Errorf("the place a turned chart painted 2 + j1 at reads %v", view.Picked)
	}
	tt.ClickAt(192, 224)
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-2) > 0.01 {
		t.Errorf("letting go on a turned chart told the app %v", got())
	}
}

// The pointer's place is an impedance read out of the same mapping the grid
// was drawn with, and only what is let go of is told to the app.
func TestPointerPicksTheImpedanceItIsOver(t *testing.T) {
	var view View
	tt, _, got := chartTester(320, 320, Props{View: &view, Label: "Feeder"})

	tt.Move(224, 128)
	tt.Frame()
	if !view.Shown {
		t.Fatal("the pointer on the chart's face reads nothing")
	}
	if math.Abs(view.Picked.R-2) > 0.01 || math.Abs(view.Picked.X-1) > 0.01 {
		t.Errorf("224,128 read as %v, want the 2 + j1 painted there", view.Picked)
	}
	if n := len(got()); n != 0 {
		t.Errorf("moving the pointer told the app %v, want a reading only", got())
	}

	tt.ClickAt(224, 128)
	tt.Frame()
	if p := got(); len(p) != 1 || math.Abs(p[0].R-2) > 0.01 || math.Abs(p[0].X-1) > 0.01 {
		t.Errorf("letting go there told the app %v", got())
	}
}

// Off the disk there is no passive impedance to read, so the pointer there
// reads nothing and lets go of nothing - even after it had a reading to
// carry, which is what a drag that strayed past the edge must not hand over
// as a measurement.
func TestPointerOffTheDiskReadsNothing(t *testing.T) {
	var view View
	tt, _, got := chartTester(320, 320, Props{View: &view, Label: "Feeder"})

	tt.Move(224, 128)
	tt.Frame()
	if !view.Shown {
		t.Fatal("a place on the chart's face reads nothing")
	}
	// The box's corner is 1.37 of the radius out, where more than the whole
	// of the wave would have to come back.
	tt.Move(5, 5)
	tt.Frame()
	if view.Shown {
		t.Errorf("the box's corner reads %v, where nothing passive is", view.Picked)
	}
	tt.ClickAt(5, 5)
	tt.Frame()
	if n := len(got()); n != 0 {
		t.Errorf("letting go off the chart told the app %v", got())
	}
}

// The arrows walk a reading about the chart and Enter gives it, which is what
// makes the chart a control rather than a picture. Walking out to the open
// circuit used to lose the reading altogether: the place was kept only as an
// impedance, and an open circuit's figures round-trip to nothing at all.
func TestArrowsWalkTheReadingAroundTheChart(t *testing.T) {
	var view View
	tt, _, got := chartTester(320, 320, Props{View: &view, Label: "Feeder"})

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Feeder") {
		t.Fatal("Tab does not focus the chart")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	// A step of the radius out from the matched centre reflects 0.02 of the
	// wave, which reads back as a resistance of 1.04 and no reactance.
	if math.Abs(view.Picked.R-1.0408163265306123) > 1e-9 || math.Abs(view.Picked.X) > 1e-9 {
		t.Errorf("one step right reads %v", view.Picked)
	}
	if n := len(got()); n != 0 {
		t.Errorf("an arrow told the app %v, want a reading until Enter", got())
	}

	for range 100 {
		tt.Key(0, ui.KeyRight)
	}
	tt.Frame()
	if !view.Shown {
		t.Fatal("walking out to the edge of the chart lost the reading")
	}
	if m := view.gamma.Magnitude(); m > 1 {
		t.Errorf("the reading walked %v of the radius out, off the disk", m)
	}
	if s := FormatZ(view.Picked); s != infinity {
		t.Errorf("the open circuit reads %q, want it said as an open", s)
	}
	// An app works its own numbers out of the place rather than out of the
	// impedance it is read as, since an open circuit's figures do not map
	// back onto the chart at all.
	if g := view.Place(); g != (Gamma{Re: 1}) {
		t.Errorf("Place reads %+v at the open circuit, want the edge it stands on", g)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if p := got(); len(p) != 1 || !math.IsInf(p[0].R, 1) {
		t.Errorf("Enter told the app %v", got())
	}
	// The reading is painted, not text, so a screen reader only hears it
	// from what the chart says about itself.
	info, ok := tt.Access("Feeder")
	if !ok {
		t.Fatal("the chart is not in the accessibility tree")
	}
	if want := FormatZ(view.Picked); info.Description != want {
		t.Errorf("the chart says %q about itself, want %q", info.Description, want)
	}
}

// A chart with nothing moving in it asks for no frames: it is painted once,
// and the window is left alone until the data or the pointer says something.
func TestStillChartAsksNoFrames(t *testing.T) {
	tt, _, _ := chartTester(320, 320, Props{
		Points: []Point{{Z: Z{R: 1.92, X: -0.34}, Name: "Input", VSWR: true}},
		Labels: Labels{Rings: true, Resistance: true, Reactance: true},
	})
	if n := framesAt(tt); n != 0 {
		t.Errorf("a chart at rest asked for %d frames", n)
	}
}

// framesAt counts the frames a view asks for over a second of still input,
// after it has been shown and left to settle its own size.
func framesAt(tt *ui.Tester) int {
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	asked := 0
	for range 60 {
		tt.Advance(time.Second / 60)
		if tt.FramePending() {
			asked++
			tt.Frame()
		}
	}
	return asked
}

// A picture of a whole chart, for a person to look at: MM_FRAMES names the
// directory to write it into, and nothing of the pixels is asserted. Both
// appearances are written, since the chart's grid and its figures are colors
// of the theme's and are read against either.
func TestChartPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	// A feeder's sweep through a band, running out toward the edge of the
	// chart, and the two measurements it is between.
	var sweep []Z
	for i := range 41 {
		m := 0.3 + float64(i)*0.012
		sweep = append(sweep, At(math.Pi*(0.6-float64(i)*0.022), m).Z())
	}
	for _, dark := range []bool{false, true} {
		name := "smithchart.png"
		if dark {
			name = "smithchart-dark.png"
		}
		var view View
		var pal Palette
		tt := ui.NewTester(func(c *ui.Context) {
			pal = DefaultPalette(c.Theme())
			Chart(c, Props{
				View:    &view,
				Palette: &pal,
				Label:   "Feeder",
				Labels:  Labels{Rings: true, Resistance: true, Reactance: true},
				Points: []Point{
					{Z: Z{R: 1.92, X: -0.34}, Name: "Input"},
					{Z: Z{R: 0.35, X: 0.9}, Name: "Load", VSWR: true},
				},
				Traces: []Trace{{Name: "Sweep", Points: sweep}},
				OnPick: func(Z) {},
			})
		}, 560, 480)
		tt.SetDark(dark)
		tt.Frame()
		// The disk a box of these sizes leaves is 220 of a radius, so this is
		// a reflection of 0.5 + j0.4: a reading under the pointer, and the
		// figures written with it.
		tt.Move(390, 152)
		tt.Frame()
		saveShot(t, dir, name, tt.Image())
	}
	// And the whole graduated chart beside them, for a person to compare
	// against the printed one: the three columns of the rim, the dense net
	// under the grid, and the chart held upside down as an admittance one is
	// read. None of the pixels are asserted.
	var pal Palette
	tt := ui.NewTester(func(c *ui.Context) {
		pal = DefaultPalette(c.Theme())
		Chart(c, Props{
			Palette: &pal,
			Label:   "Feeder",
			Labels:  AllLabels(),
			Rotate:  180,
			Points: []Point{
				{Z: Z{R: 1.92, X: -0.34}, Name: "Input", VSWR: true},
			},
			Traces: []Trace{{Name: "Sweep", Points: sweep}},
		})
	}, 560, 480)
	tt.Frame()
	saveShot(t, dir, "smithchart-full.png", tt.Image())
}

// painted counts the pixels of one color in a box of the picture, which is
// how a line drawn in the wrong place is caught without a person looking.
func painted(img *image.RGBA, x, y, w, h int, c ui.Color) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if isColor(img.RGBAAt(px, py), c) {
				n++
			}
		}
	}
	return n
}

// isColor says whether a painted pixel is that color at all of it.
func isColor(p color.RGBA, c ui.Color) bool {
	return p.A == 255 && p.R == c.R && p.G == c.G && p.B == c.B
}

// paintedBlend counts the pixels that are the color partway over what it
// crossed, which is how a turned figure is found at all: laid along the tangent
// rather than on the pixel grid, its glyphs are anti-aliased into blends of
// their color with the face behind them, and hardly one pixel of them is pure.
func paintedBlend(img *image.RGBA, x, y, w, h int, c, over ui.Color) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			p := img.RGBAAt(px, py)
			if p.A != 255 {
				continue
			}
			between, inked := true, 0
			for _, ch := range []struct{ got, from, to uint8 }{
				{p.R, over.R, c.R}, {p.G, over.G, c.G}, {p.B, over.B, c.B},
			} {
				lo, hi := int(ch.from), int(ch.to)
				if lo > hi {
					lo, hi = hi, lo
				}
				if v := int(ch.got); v < lo-2 || v > hi+2 {
					between = false
				}
				d := int(ch.got) - int(ch.from)
				if d < 0 {
					d = -d
				}
				inked = max(inked, d)
			}
			if between && inked > 16 {
				n++
			}
		}
	}
	return n
}

func saveShot(t *testing.T, dir, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
