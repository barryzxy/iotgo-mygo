package smithchart

import (
	"image"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A matched line is the flat answer the whole of the chart is drawn around:
// nothing comes back, so there is nothing to meet the wave that was sent and
// the voltage stands the same at every place along it.
func TestMatchedLineStandsEverywhereTheSame(t *testing.T) {
	for _, d := range []float64{0, 0.1, 0.25, 0.4, 0.5, 3} {
		if v := StandingWaveAt(Gamma{}, d); !nearly(v, 1) {
			t.Errorf("a matched line stands %v of what was sent at %v wavelengths", v, d)
		}
		// Said as a share of the tallest it ever stands, which is how the
		// envelope is painted, it is the same flat answer.
		if v := waveTall(Gamma{}, d); !nearly(v, 1) {
			t.Errorf("a matched line's wave reads %v of its own crest", v)
		}
	}
}

// A line that returns everything stands twice what was sent where the two waves
// agree and nothing where they cancel - and they cancel a quarter of a
// wavelength apart, which is the distance a slotted line's probe has to move to
// find the next null.
func TestTotalReflectionStandsAndFalls(t *testing.T) {
	g := Gamma{Re: 1}
	if v := StandingWaveAt(g, 0); !nearly(v, 2) {
		t.Errorf("at a short that returns everything the wave stands %v, want twice what was sent", v)
	}
	if v := StandingWaveAt(g, 0.25); !nearly(v, 0) {
		t.Errorf("a quarter of a wavelength on the wave stands %v, want nothing", v)
	}
	// Half a wavelength further it stands high again, which is the whole of the
	// story: nothing past that is said that was not said before.
	if v := StandingWaveAt(g, 0.5); !nearly(v, 2) {
		t.Errorf("half a wavelength on the wave stands %v, want back where it began", v)
	}
}

// The wave's tallest over its least is the standing wave ratio the same point
// on the chart already gives, and the pattern turns over every half wavelength
// - which is what makes the envelope worth laying along the rim's own scale
// rather than only telling the caller the ratio.
func TestStandingWaveAlongTheLineIsTheChartSaid(t *testing.T) {
	for _, g := range []Gamma{Gamma{Re: 0.5}, At(math.Pi/3, 0.8), At(-2.4, 0.25), At(0.1, 0.05)} {
		// The waves agree where their phases do, and disagree a half turn on.
		peak := StandingWaveAt(g, g.Angle()/(4*math.Pi))
		trough := StandingWaveAt(g, (g.Angle()+math.Pi)/(4*math.Pi))
		if want := g.VSWR(); math.Abs(peak/trough-want) > 1e-9*math.Max(1, want) {
			t.Errorf("%+v: the line reads %v of a ratio, the chart %v", g, peak/trough, want)
		}
		at := g.Angle() / (4 * math.Pi)
		if a, b := StandingWaveAt(g, at), StandingWaveAt(g, at+0.5); math.Abs(a-b) > 1e-9 {
			t.Errorf("%+v: the wave's period is not a half wavelength (%v against %v)", g, a, b)
		}
		// The envelope is told as a share of the tallest, so its crest is one
		// and its node is the ratio read upside down - the meter's own answer.
		if v := waveTall(g, g.Angle()/(4*math.Pi)); !nearly(v, 1) {
			t.Errorf("%+v: its own crest reads %v of itself", g, v)
		}
		if want := (1 - g.Magnitude()) / (1 + g.Magnitude()); math.Abs(waveTall(g, (g.Angle()+math.Pi)/(4*math.Pi))-want) > 1e-9 {
			t.Errorf("%+v: its node reads %v, want %v", g, waveTall(g, (g.Angle()+math.Pi)/(4*math.Pi)), want)
		}
	}
}

// The envelope is sampled along the disk's own diameter, the load at one end
// and half a wavelength at the other, so that the curve, the shading and the
// ticks are all read off one set of places rather than each from its own
// formula - and a matched line comes out of it as the flat band it is.
func TestWaveEnvelopeRunsAlongTheDiameter(t *testing.T) {
	cs := waveCrests(At(math.Pi/5, 0.5), 0.25)
	if len(cs) != waveSamples {
		t.Fatalf("the envelope is sampled at %d places", len(cs))
	}
	// The load stands at one edge of the disk and half a wavelength at the
	// other, and the middle of the line is one of the samples.
	if !nearly(float64(cs[0].at), -1) || !nearly(float64(cs[len(cs)-1].at), 1) {
		t.Errorf("the envelope runs from %v to %v, not across the disk's diameter", cs[0].at, cs[len(cs)-1].at)
	}
	if !nearly(float64(cs[waveSamples/2].at), 0) {
		t.Errorf("the middle of the line stands at %v", cs[waveSamples/2].at)
	}
	for i := 1; i < len(cs); i++ {
		if !(cs[i].at > cs[i-1].at) {
			t.Fatalf("the samples step back at %d", i)
		}
	}
	// Half a wavelength is the whole of the wave, so the two ends of the disk
	// are read the same way about.
	if math.Abs(float64(cs[0].tall)-float64(cs[len(cs)-1].tall)) > 1e-3 {
		t.Errorf("the envelope ends %v off where it began, though both stand half a wavelength apart",
			float64(cs[0].tall)-float64(cs[len(cs)-1].tall))
	}
	// Nothing reaches past the share of the radius it was told to, and its
	// crest does reach it: the tallest sample is a whole antinode because a
	// half wavelength is the span and the wave has one crest in every one of
	// them.
	var hi, lo float32 = 0, 1e9
	for _, c := range cs {
		if c.tall > hi {
			hi = c.tall
		}
		if c.tall < lo {
			lo = c.tall
		}
	}
	if hi > 0.25 || hi < 0.24 {
		t.Errorf("the envelope's crest stands %v of the radius off the axis, of the 0.25 it was given", hi)
	}
	// Its ratio is the chart's own, read back off the curve as it was sampled.
	if want := At(math.Pi/5, 0.5).VSWR(); math.Abs(float64(hi/lo)-want) > 0.05*want {
		t.Errorf("the sampled envelope reads %v of a ratio, the chart %v", float64(hi/lo), want)
	}
	// A matched line is one flat band, everywhere as tall as it was told to be.
	for _, c := range waveCrests(Gamma{}, 0.25) {
		if math.Abs(float64(c.tall)-0.25) > 1e-3 {
			t.Fatalf("a matched line's envelope dips to %v off the axis", c.tall)
		}
	}
}

// The standing wave is painted of its own colour inside the disk, mirrored
// about the axis it is laid along: it is the same measurement the chart is
// holding, said along the line, and a band hanging off the axis or running out
// past the edge would be read as something else entirely.
func TestStandingWaveIsPaintedAlongTheAxis(t *testing.T) {
	tt, pal, _ := chartTester(320, 320, Props{
		Points: []Point{{Z: Z{R: 0.4, X: 0.8}}},
		Labels: Labels{StandingWave: true},
	})
	img := tt.Image()
	if n := painted(img, 0, 0, 320, 320, pal.Wave); n < 200 {
		t.Fatalf("the standing wave gave %d pixels, want a band across the disk", n)
	}
	above := painted(img, 0, 90, 320, 69, pal.Wave)
	below := painted(img, 0, 162, 320, 69, pal.Wave)
	if above == 0 || below < above*9/10 || above < below*9/10 {
		t.Errorf("the envelope stands %v pixels above the axis and %v below it, want the same both ways", above, below)
	}
	// The line runs on past both ends of the chart, so the band is kept inside
	// the disk rather than squared off into the margin the figures live in.
	for _, c := range [][2]int{{2, 2}, {317, 2}, {2, 317}, {317, 317}} {
		if p := img.RGBAAt(c[0], c[1]); isColor(p, pal.Wave) {
			t.Errorf("the wave was painted in the box's corner at %v", c)
		}
	}
}

// waveBounds is the box the wave's own colour covers, which is where an
// envelope laid along the wrong diameter shows: a chart standing its line up
// covers a tall thin box, and one laid across the window a wide short one.
func waveBounds(img *image.RGBA, c s.Color) (w, h int) {
	x0, y0, x1, y1 := 1<<30, 1<<30, -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if !isColor(img.RGBAAt(x, y), c) {
				continue
			}
			x0, y0 = min(x0, x), min(y0, y)
			x1, y1 = max(x1, x), max(y1, y)
		}
	}
	return x1 - x0 + 1, y1 - y0 + 1
}

// A chart turned to be read the other way lays its line along its own
// diameter: the wave runs from the load out to the generator, and the load is
// wherever the chart is being read from, not wherever the window happens to put
// the real axis.
func TestATurnedChartLaysItsWaveAlongItsOwnDiameter(t *testing.T) {
	props := Props{
		Points: []Point{{Z: Z{R: 0.4, X: 0.8}}},
		Labels: Labels{StandingWave: true},
	}
	tt, pal, _ := chartTester(320, 320, props)
	w, h := waveBounds(tt.Image(), pal.Wave)
	if w <= h {
		t.Errorf("a straight chart's wave covers %d x %d, want a band across the disk", w, h)
	}
	// A quarter turn stands the disk's real axis up, so the same reading is the
	// same band turned with it - and a wave that followed the window instead of
	// the disk would still be painted across it.
	props.Rotate = 90
	tt, pal, _ = chartTester(320, 320, props)
	w, h = waveBounds(tt.Image(), pal.Wave)
	if h <= w {
		t.Errorf("a turned chart's wave covers %d x %d, want it running down its own diameter", w, h)
	}
	// And it is the same band, only held further round: nothing about the
	// measurement changed.
	turned := painted(tt.Image(), 0, 0, 320, 320, pal.Wave)
	props.Rotate = 0
	straight, _, _ := chartTester(320, 320, props)
	if b := painted(straight.Image(), 0, 0, 320, 320, pal.Wave); turned < b*9/10 || turned > b*11/10 {
		t.Errorf("the turned chart painted %d pixels of wave against the straight one's %d", turned, b)
	}
}

// With nothing to say the wave says nothing: an envelope drawn of no
// measurement is a band laid across the grid, and a caller that switched the
// feature on with an empty chart would be shown a wave rather than a gap.
func TestStandingWaveSaysNothingWithoutAReading(t *testing.T) {
	tt, pal, _ := chartTester(320, 320, Props{Labels: Labels{StandingWave: true}})
	if n := painted(tt.Image(), 0, 0, 320, 320, pal.Wave); n != 0 {
		t.Errorf("%d pixels of standing wave were painted with no measurement on the chart", n)
	}
	// A point off the disk is no measurement either, though it is still listed.
	tt, pal, _ = chartTester(320, 320, Props{
		Points: []Point{{Z: Z{R: -0.5, X: 2}}},
		Labels: Labels{StandingWave: true},
	})
	if n := painted(tt.Image(), 0, 0, 320, 320, pal.Wave); n != 0 {
		t.Errorf("%d pixels of standing wave were painted of a reading off the disk", n)
	}
}
