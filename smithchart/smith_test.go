package smithchart

import (
	"math"
	"testing"
)

// The mapping is what every figure on the chart is read through, so it is
// pinned at the places a printed chart can be checked against rather than at
// whatever the formula happens to give.
func TestGammaPinsThePointsAChartIsKnownBy(t *testing.T) {
	for _, tc := range []struct {
		z        Z
		g        Gamma
		inside   bool
		vswr     float64
		reactive bool
	}{
		// A matched load reflects nothing, wherever it is on the scale.
		{z: Z{R: 1}, g: Gamma{}, inside: true, vswr: 1},
		// A short is the left-hand edge, and an open would be the right.
		{z: Z{R: 0}, g: Gamma{Re: -1}, inside: true, vswr: math.Inf(1)},
		{z: Z{X: 1}, g: Gamma{Im: 1}, inside: true, vswr: math.Inf(1), reactive: true},
		// Three times the reference reads a third of the wave back, and
		// stands a wave ratio of three: for a plain resistance the ratio is
		// the resistance, whichever side of matched it is on.
		{z: Z{R: 3}, g: Gamma{Re: 0.5}, inside: true, vswr: 3},
		// An inductance above the axis, a capacitance below it: the sign of
		// the imaginary part is the one thing a chart cannot afford to lose.
		{z: Z{R: 2, X: 1}, g: Gamma{Re: 0.4, Im: 0.2}, inside: true, vswr: 2.618033988749895},
		{z: Z{R: 2, X: -1}, g: Gamma{Re: 0.4, Im: -0.2}, inside: true, vswr: 2.618033988749895},
		// A negative resistance is off the disk, and stays there.
		{z: Z{R: -0.5, X: 1}, g: Gamma{Re: 0.2, Im: 1.6}},
	} {
		got := FromZ(tc.z)
		if !nearly(got.Re, tc.g.Re) || !nearly(got.Im, tc.g.Im) {
			t.Errorf("FromZ(%v) = %v%v, want %v%v", tc.z, got.Re, got.Im, tc.g.Re, tc.g.Im)
			continue
		}
		if got.Inside() != tc.inside {
			t.Errorf("FromZ(%v) says Inside is %v", tc.z, tc.inside)
		}
		if back := got.Z(); !nearly(back.R, tc.z.R) || !nearly(back.X, tc.z.X) {
			t.Errorf("%v read back as %v", tc.z, back)
		}
		if !tc.inside {
			continue
		}
		if v := got.VSWR(); !nearly(v, tc.vswr) {
			t.Errorf("%v stands a wave ratio of %v, want %v", tc.z, v, tc.vswr)
		}
		if tc.reactive {
			// On the edge at the top of the chart the resistance is nothing
			// at all, and the reactance is what was measured.
			if z := got.Z(); !nearly(z.R, 0) || !nearly(z.X, tc.z.X) {
				t.Errorf("the edge above the axis reads %v", z)
			}
		}
	}
}

// A quarter wavelength back along the line turns the plane half about, which
// is the one thing the outer scale is for: a short walked a quarter wave
// toward the generator is an open, and the scale has to say so.
func TestWavelengthScaleTurnsThePlaneAsALineDoes(t *testing.T) {
	short := FromZ(Z{R: 0})
	if got := WavelengthsToGenerator(short); !nearly(got, 0) {
		t.Errorf("the short circuit reads %v wavelengths toward the generator", got)
	}
	// Walking back takes the phase off, a quarter wavelength at a time.
	quarter := At(short.Angle()-math.Pi/2*2, short.Magnitude())
	if got := WavelengthsToGenerator(quarter); !nearly(got, 0.25) {
		t.Errorf("a quarter wave on, %v", got)
	}
	if !nearly(quarter.Re, 1) {
		t.Fatalf("a quarter wave past a short is %v, not the open circuit", quarter)
	}
	// The other column of the same ring of numbers, read the other way.
	if got := WavelengthsToLoad(short); !nearly(got, 0) {
		t.Errorf("the short circuit reads %v wavelengths toward the load", got)
	}
	top := At(math.Pi/2, 1)
	if got := WavelengthsToGenerator(top); !nearly(got, 0.125) {
		t.Errorf("the top of the chart is %v wavelengths toward the generator, want an eighth", got)
	}
	if got := WavelengthsToLoad(top); !nearly(got, 0.375) {
		t.Errorf("the top of the chart is %v toward the load, want three eighths", got)
	}
	// A half wavelength says all there is to say, so the scale comes back
	// round to where it began rather than running on.
	for _, w := range []float64{0, 0.13, 0.37, 0.499} {
		g := At(math.Pi-4*math.Pi*w, 1)
		if got := WavelengthsToGenerator(g); !nearly(got, w) {
			t.Errorf("a mark at %v wavelengths is read back as %v", w, got)
		}
	}
}

// The return loss an instrument prints and the phase a point is numbered by
// are read off the same place.
func TestReflectionFiguresComeOutOfTheSamePlace(t *testing.T) {
	g := At(math.Pi/6, 0.31622776601683794)
	if got := g.ReturnLossDB(); math.Abs(got-10) > 0.01 {
		t.Errorf("a reflection of a third of the wave returns %v dB, want 10", got)
	}
	if got := g.Angle(); math.Abs(got-math.Pi/6) > 1e-9 {
		t.Errorf("the point at pi/6 came back at %v", got)
	}
	// The centre is matched, and has no phase of its own to be read at.
	if got := (Gamma{}).Angle(); got != 0 {
		t.Errorf("the centre reads a phase of %v", got)
	}
	if got := (Gamma{}).ReturnLossDB(); !math.IsInf(got, 1) {
		t.Errorf("a matched load returns %v dB", got)
	}
}

// A reading too small for the figures shown is written without a sign, so
// that a pointer on the axis does not read a resistance of minus nothing.
func TestFiguresSayNothingOfASignTheyRoundedAway(t *testing.T) {
	for _, tc := range []struct {
		z    Z
		want string
	}{
		{Z{R: -0.001}, "0.00 + j0.00"},
		{Z{R: 1.92, X: -0.34}, "1.92 − j0.34"},
		{Z{R: 1.92, X: 0.34}, "1.92 + j0.34"},
		{Z{R: 1}, "1.00 + j0.00"},
	} {
		if got := FormatZ(tc.z); got != tc.want {
			t.Errorf("FormatZ(%v) = %q, want %q", tc.z, got, tc.want)
		}
	}
	// The right edge of the disk is where no resistance is measured, and it
	// is said as such rather than as a number that would be read.
	if got := FormatZ(Gamma{Re: 1}.Z()); got != infinity {
		t.Errorf("the open circuit reads %q", got)
	}
}

// Physical ohms and instrument figures use the same minus and infinity glyphs.
func TestFormatOhmsAndInstrumentFigures(t *testing.T) {
	z := Z{R: 1.5, X: -0.25}
	if got := FormatZOhms(z, 50); got != "75.00 − j12.50 Ω" {
		t.Errorf("FormatZOhms = %q", got)
	}
	g := FromZ(Z{R: 3})
	if got := FormatVSWR(g); got != "3.00" {
		t.Errorf("FormatVSWR = %q", got)
	}
	if got := FormatReturnLoss(g); got != "6.0 dB" {
		t.Errorf("FormatReturnLoss = %q", got)
	}
	if got := FormatReferenceZ0(50); got != "Z\u2080 = 50 \u03a9" {
		t.Errorf("FormatReferenceZ0 = %q", got)
	}
}

// nearly tells two figures apart only where it would show: an endless one is
// itself, and everything else is compared to a thousandth.
func nearly(a, b float64) bool {
	if math.IsInf(a, 1) || math.IsInf(b, 1) {
		return a == b
	}
	if math.IsNaN(a) || math.IsNaN(b) {
		return math.IsNaN(a) && math.IsNaN(b)
	}
	return math.Abs(a-b) < 1e-6
}
