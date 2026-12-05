package smithchart

import "math"

// Z is an impedance as the chart holds it, in the system's own units: R is
// its resistance and X its reactance, both already divided by the reference
// impedance (50 ohm at most feeds). What that reference was is the caller's
// business rather than the chart's, so the dividing is the caller's too.
type Z struct {
	R, X float64
}

// Gamma is a place on the chart's own plane: the reflection coefficient's
// real and imaginary parts, on the disk of radius one whose centre is a
// matched load. Its axes point right and up, as a printed chart's do; a
// window's y grows downward, and the view is what turns that over.
type Gamma struct {
	Re, Im float64
}

// FromZ is the reflection coefficient of an impedance: (z − 1) / (z + 1).
//
// A resistance below zero lands outside the disk, where nothing passive is,
// and is left there: a reading the caller should look at is not a place on
// the chart to draw, and the view leaves such a point out rather than
// sliding it to the edge and calling it measured.
func FromZ(z Z) Gamma {
	d := (z.R+1)*(z.R+1) + z.X*z.X
	if d == 0 {
		// z of −1 is where the mapping runs out of room: everything comes
		// back, and which way it comes back is not said.
		return Gamma{Re: -1}
	}
	return Gamma{
		Re: (z.R*z.R + z.X*z.X - 1) / d,
		Im: 2 * z.X / d,
	}
}

// Z is the impedance at a place on the chart: (1 + Γ) / (1 − Γ). The right
// hand edge of the disk is an open circuit, where both parts of the answer
// are beyond number, so they come back as infinities rather than as figures
// that would be read as measurements.
func (g Gamma) Z() Z {
	d := (1-g.Re)*(1-g.Re) + g.Im*g.Im
	if d == 0 {
		return Z{R: math.Inf(1), X: math.Copysign(math.Inf(1), g.Im)}
	}
	return Z{
		R: (1 - g.Re*g.Re - g.Im*g.Im) / d,
		X: 2 * g.Im / d,
	}
}

// Magnitude is |Γ|, the share of the wave that comes back.
func (g Gamma) Magnitude() float64 { return math.Hypot(g.Re, g.Im) }

// Angle is the reflection coefficient's phase in radians, from -pi to pi,
// read the way a chart's outer scale is: from the right-hand edge, turning
// anticlockwise toward the top. The centre has no phase of its own, and says
// so as zero.
func (g Gamma) Angle() float64 { return math.Atan2(g.Im, g.Re) }

// Inside says whether the place is on the chart's disk, where every passive
// impedance is. A point off it came from a negative resistance, and there is
// nothing to draw there.
func (g Gamma) Inside() bool { return g.Magnitude() <= 1 }

// At is the place on the chart a reflection coefficient of that size at that
// angle is, with the angle in radians and turning anticlockwise from the
// right-hand edge, as Angle reads it.
func At(angle, magnitude float64) Gamma {
	return Gamma{
		Re: magnitude * math.Cos(angle),
		Im: magnitude * math.Sin(angle),
	}
}

// VSWR is the standing-wave ratio the point implies: one at a matched load,
// and beyond number at the edge of the chart, where everything comes back.
func (g Gamma) VSWR() float64 {
	m := g.Magnitude()
	if m >= 1 {
		return math.Inf(1)
	}
	return (1 + m) / (1 - m)
}

// ReturnLossDB is how much of the wave comes back, in decibels, said the way
// an instrument says it: as a positive number that grows as less comes back,
// so a matched load is beyond measure and a short is nothing at all.
func (g Gamma) ReturnLossDB() float64 {
	m := g.Magnitude()
	if m <= 0 {
		return math.Inf(1)
	}
	return -20 * math.Log10(m)
}

// WavelengthsToGenerator is what the chart's outer scale reads at that place:
// how far back along the line, in wavelengths, one must go for a reflection
// of that phase. A half wavelength turns the plane once about, so the scale
// runs from 0 to 0.5 and begins again; it grows clockwise, since walking
// toward the generator turns the coefficient the other way, and it starts at
// the short circuit at the left-hand edge, where a stub of no length at all
// is measured.
func WavelengthsToGenerator(g Gamma) float64 {
	return wrapHalf(0.25 - g.Angle()/(4*math.Pi))
}

// WavelengthsToLoad is the same ring of numbers read the other way about,
// which is the second column a printed chart carries beside it: the other
// scale starts at the same place and runs the other way, so the two add up to
// a half wavelength wherever the point stands.
func WavelengthsToLoad(g Gamma) float64 {
	return wrapHalf(0.5 - WavelengthsToGenerator(g))
}

// wrapHalf brings a share of a wavelength into the scale's own 0 to 0.5,
// the distance in which the chart has said everything it has to say.
func wrapHalf(v float64) float64 {
	const half = 0.5
	return math.Mod(math.Mod(v, half)+half, half)
}
