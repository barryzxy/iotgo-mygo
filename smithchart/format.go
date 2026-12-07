package smithchart

import (
	"math"
	"strconv"
	"strings"
)

// The figures a chart writes are its own; the minus and the infinity are the
// ones its numbers are said with.
const (
	minus    = "−"
	plus     = "+"
	infinity = "∞"
	unknown  = "—"
)

// figure writes a reading with that many decimals, with the minus a chart's
// own numbers carry. A reading too small to show at that many decimals is
// written as none at all, whichever way the sign of the number that rounded
// away came out.
func figure(v float64, decimals int) string {
	if math.Abs(v) < math.Pow(10, -float64(decimals))/2 {
		v = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	return strings.Replace(s, "-", minus, 1)
}

// formatValue writes one of the grid's figures, which are named without
// trailing zeros: the rings are 0.2 and 5, not 0.20 and 5.00.
func formatValue(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'g', -1, 64), "-", minus, 1)
}

// FormatZ writes an impedance as a chart's figure has it, with the
// reactance under a sign of its own so that a capacitance reads 1.92 − j0.34
// rather than with a minus in the middle of a number. The disk's right edge
// is an open circuit, where no resistance is measured, and it says so. An app
// with the same reading to write beside the chart uses it too, so that the
// two cannot come to say different things about one measurement.
func FormatZ(z Z) string {
	if math.IsNaN(z.R) || math.IsNaN(z.X) {
		return unknown
	}
	if math.IsInf(z.R, 1) {
		return infinity
	}
	sign := plus
	if z.X <= -0.005 {
		sign = minus
	}
	return figure(z.R, 2) + " " + sign + " j" + figure(math.Abs(z.X), 2)
}

// FormatGamma writes a reflection coefficient as the second line of a
// reading: how much of the wave comes back, and at what phase. The centre
// has no phase of its own and says nothing but its size.
func FormatGamma(g Gamma) string {
	m := figure(g.Magnitude(), 2)
	if g.Magnitude() == 0 {
		return "|Γ| " + m
	}
	return "|Γ| " + m + " ∠ " + figure(g.Angle()*180/math.Pi, 1) + "°"
}

// FormatZOhms writes normalized Z as physical R+jX at reference z0 (ohms).
func FormatZOhms(z Z, z0 float64) string {
	if z0 <= 0 {
		return unknown
	}
	r, x := DenormalizeZ(z, z0)
	if math.IsNaN(r) || math.IsNaN(x) {
		return unknown
	}
	if math.IsInf(r, 1) {
		return infinity + " Ω"
	}
	sign := plus
	if x <= -0.005 {
		sign = minus
	}
	return figure(r, 2) + " " + sign + " j" + figure(math.Abs(x), 2) + " Ω"
}

// FormatVSWR writes the standing-wave ratio at g.
func FormatVSWR(g Gamma) string {
	v := g.VSWR()
	if math.IsInf(v, 1) {
		return infinity
	}
	if math.IsNaN(v) {
		return unknown
	}
	return figure(v, 2)
}

// FormatReturnLoss writes return loss in dB the way an instrument labels it.
func FormatReturnLoss(g Gamma) string {
	v := g.ReturnLossDB()
	if math.IsInf(v, 1) {
		return infinity + " dB"
	}
	if math.IsNaN(v) {
		return unknown
	}
	return figure(v, 1) + " dB"
}

// FormatWavelengths writes a rim figure with the chart's own minus sign.
func FormatWavelengths(v float64) string {
	if math.IsNaN(v) {
		return unknown
	}
	return figure(v, 3)
}

// FormatReferenceZ0 writes the chart's reference impedance caption.
func FormatReferenceZ0(z0 float64) string {
	if z0 <= 0 || math.IsNaN(z0) {
		return unknown
	}
	return "Z\u2080 = " + figure(z0, 0) + " \u03a9"
}
