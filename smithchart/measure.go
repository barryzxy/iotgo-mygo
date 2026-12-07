package smithchart

import "math"

// NormalizeZ divides physical R+jX by z0. z0 must be positive.
func NormalizeZ(rOhm, xOhm, z0 float64) (Z, bool) {
	if z0 <= 0 || !matchFinite(rOhm) || !matchFinite(xOhm) {
		return Z{}, false
	}
	return Z{R: rOhm / z0, X: xOhm / z0}, true
}

// DenormalizeZ multiplies normalized Z by z0.
func DenormalizeZ(z Z, z0 float64) (rOhm, xOhm float64) {
	if z0 <= 0 {
		return math.NaN(), math.NaN()
	}
	return z.R * z0, z.X * z0
}

// ZFromReflectCoeff maps |Γ| and phase (radians, anticlockwise from +Re) to Z.
func ZFromReflectCoeff(mag, phaseRad float64) Z {
	if mag < 0 {
		mag = 0
	}
	return At(phaseRad, mag).Z()
}

// GammaMagFromVSWR is |Γ| implied by a standing-wave ratio (≥ 1).
func GammaMagFromVSWR(vswr float64) (float64, bool) {
	if vswr < 1 || math.IsInf(vswr, 1) {
		if math.IsInf(vswr, 1) {
			return 1, true
		}
		return 0, false
	}
	return (vswr - 1) / (vswr + 1), true
}

// ZFromVSWRPhase builds Z from VSWR and reflection phase when magnitude alone
// is what the instrument reported.
func ZFromVSWRPhase(vswr, phaseRad float64) (Z, bool) {
	mag, ok := GammaMagFromVSWR(vswr)
	if !ok {
		return Z{}, false
	}
	z := ZFromReflectCoeff(mag, phaseRad)
	return z, ValidLoadZ(z) || InsideUnitDisk(z)
}

// GammaMagFromPowerRatio is |Γ| from reflected and forward power (linear watts).
// The ratio must not exceed one; pFwd must be positive.
func GammaMagFromPowerRatio(pRef, pFwd float64) (float64, bool) {
	if pFwd <= 0 || pRef < 0 || !matchFinite(pRef) || !matchFinite(pFwd) {
		return 0, false
	}
	ratio := pRef / pFwd
	if ratio > 1.000001 {
		return 0, false
	}
	return math.Sqrt(ratio), true
}

// WattsFromDBm converts dBm to linear watts.
func WattsFromDBm(dBm float64) float64 {
	if !matchFinite(dBm) {
		return math.NaN()
	}
	return math.Pow(10, dBm/10) / 1000
}

// ZFromForwardReflectWatts builds normalized Z from forward/reflected power,
// reflection phase (radians), and reference z0 (ohms). Phase must come from a
// direction-finding or bridge measurement; power alone only fixes |Γ|.
func ZFromForwardReflectWatts(pFwd, pRef, phaseRad, z0 float64) (Z, bool) {
	mag, ok := GammaMagFromPowerRatio(pRef, pFwd)
	if !ok {
		return Z{}, false
	}
	z := ZFromReflectCoeff(mag, phaseRad)
	if z0 > 0 {
		// z is already normalized on the chart plane; z0 is for callers who
		// also show physical ohms via DenormalizeZ.
		_ = z0
	}
	return z, InsideUnitDisk(z) && z.R > 0
}

// ZFromForwardReflectDBm is the dBm form of ZFromForwardReflectWatts.
func ZFromForwardReflectDBm(pFwdDBm, pRefDBm, phaseRad, z0 float64) (Z, bool) {
	return ZFromForwardReflectWatts(WattsFromDBm(pFwdDBm), WattsFromDBm(pRefDBm), phaseRad, z0)
}

// SweepTrace builds a frequency-tinted trace with direction arrows.
func SweepTrace(points []Z, freqHz []float64, pal Palette) Trace {
	tr := Trace{
		Points:       append([]Z(nil), points...),
		FreqHz:       append([]float64(nil), freqHz...),
		FreqGradient: len(freqHz) == len(points) && len(points) > 1,
		Arrows:       len(points) > 2,
	}
	if tr.Color.A == 0 {
		tr.Color = pal.Trace
	}
	return tr
}
