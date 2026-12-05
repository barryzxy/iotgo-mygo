package smithchart

import (
	"math"
	"strconv"
)

// Circle is one of the grid's whole rings, on the chart's own plane: its
// centre and its radius in units of the disk's radius, with the axes
// pointing right and up. A view is what turns it over into a window's y.
type Circle struct {
	CX, CY, R float64
}

// Arc is the part of a circle that lies on the disk, told as the circle it
// belongs to and the two angles its ends stand at, in radians round its own
// centre, anticlockwise from the right.
type Arc struct {
	CX, CY, R float64
	From, To  float64
}

// At is the point on a ring at that angle.
func (c Circle) At(angle float64) Gamma {
	return Gamma{
		Re: c.CX + c.R*math.Cos(angle),
		Im: c.CY + c.R*math.Sin(angle),
	}
}

// Sweep is how far the arc turns from its first end to its second, said as
// the shorter way about. A reactance arc is always the shorter piece of its
// circle, since the circle it lies on has its centre off the disk; taking
// the long way would paint the arc that is outside the chart, where nothing
// passive is measured at all.
func (a Arc) Sweep() float64 {
	d := a.To - a.From
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d <= -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// At is the point a fraction of the way along the arc, from its first end at
// zero to its second at one.
func (a Arc) At(f float64) Gamma {
	return Circle{CX: a.CX, CY: a.CY, R: a.R}.At(a.From + a.Sweep()*f)
}

// ResistanceRing is the circle of points whose impedance has that real part:
// centred at (r/(1+r), 0), reaching from the open circuit at the disk's
// right edge in to the point r names. Zero resistance is the disk's own edge,
// and a negative or endless one is no circle at all, which is what the second
// answer says.
func ResistanceRing(r float64) (Circle, bool) {
	if !(r >= 0) || math.IsInf(r, 1) {
		return Circle{}, false
	}
	return Circle{CX: r / (1 + r), R: 1 / (1 + r)}, true
}

// ReactanceRing is the arc of points whose impedance has that imaginary
// part: of the circle centred at (1, 1/x) with radius 1/|x|, the piece the
// disk keeps. All of them run through the open circuit at the right edge,
// which is why no reactance is named there, and a reactance of none at all is
// the real axis rather than an arc.
func ReactanceRing(x float64) (Arc, bool) {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return Arc{}, false
	}
	cy := 1 / x
	// Where the circle meets the disk's edge again, the far end of the arc.
	end := Gamma{Re: (x*x - 1) / (x*x + 1), Im: 2 * x / (x*x + 1)}
	return Arc{
		CX:   1,
		CY:   cy,
		R:    math.Abs(cy),
		From: math.Atan2(-cy, 0),
		To:   math.Atan2(end.Im-cy, end.Re-1),
	}, true
}

// VSWRCircle is the ring of points standing that much of a reflection off the
// matched centre: |Γ| = (v − 1) / (v + 1). A ratio of one is the centre
// itself and asks for no ring, and below one there is nothing to ring.
func VSWRCircle(v float64) (Circle, bool) {
	if !(v > 1) || math.IsInf(v, 1) {
		return Circle{}, false
	}
	return Circle{R: (v - 1) / (v + 1)}, true
}

// ResistanceLabel is where a resistance ring is numbered: where it crosses
// the real axis on its way out to the short circuit. The other crossing, at
// the right edge, is where every ring passes and nothing is read there.
func ResistanceLabel(r float64) Gamma {
	return Gamma{Re: (r - 1) / (r + 1)}
}

// ReactanceLabel is where a reactance arc is numbered: at the end of it away
// from the open circuit, on the arc rather than off the chart, since every
// one of them has to be numbered where its own curve runs out.
func ReactanceLabel(x float64) Gamma {
	a, ok := ReactanceRing(x)
	if !ok {
		return Gamma{}
	}
	g := a.At(1)
	m := g.Magnitude()
	if m == 0 {
		return g
	}
	return Gamma{Re: g.Re / m * arcLabel, Im: g.Im / m * arcLabel}
}

// RimMark is one mark of the scale round the chart's edge: the angle it
// stands at, anticlockwise from the right-hand edge as Angle reads it, and
// what it is numbered where the scale is numbered at all.
type RimMark struct {
	Angle float64
	Label string
}

// rimStep and rimLabel are the scale a chart whose caller asked for none
// draws: a mark every 0.02 of a wavelength toward the generator and a number
// every 0.1 of them, as a printed chart carries it.
const (
	rimStep  = 0.02
	rimLabel = 0.1
)

// RimTicks are the marks of the wavelengths-toward-generator scale: a half
// wavelength round the disk, a mark every step and a number every label. The
// scale begins at the short circuit on the left and grows clockwise, which is
// why the angle is π with the distance taken off four times.
func RimTicks(step, label float64) []RimMark {
	if !(step > 0) || label < step {
		return nil
	}
	var out []RimMark
	for i := 0; ; i++ {
		w := float64(i) * step
		if w >= 0.5 {
			break
		}
		m := RimMark{Angle: math.Pi - 4*math.Pi*w}
		if k := w / label; math.Abs(k-math.Round(k)) < 1e-9 {
			m.Label = strconv.FormatFloat(math.Round(k)*label, 'f', 2, 64)
		}
		out = append(out, m)
	}
	return out
}

// DefaultResistance and DefaultReactance are the rings a chart whose caller
// named none draws, as a printed chart carries them. Returning a slice each
// time keeps them from being written through.
func DefaultResistance() []float64 { return []float64{0.2, 0.5, 1, 2, 5} }

func DefaultReactance() []float64 {
	return []float64{-5, -2, -1, -0.5, -0.2, 0.2, 0.5, 1, 2, 5}
}
