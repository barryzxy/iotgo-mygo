package smithchart

import "math"

// NormalizeZ 用 z0 除物理 R+jX 得到归一化值。z0 必须为正。
func NormalizeZ(rOhm, xOhm, z0 float64) (Z, bool) {
	if z0 <= 0 || !matchFinite(rOhm) || !matchFinite(xOhm) {
		return Z{}, false
	}
	return Z{R: rOhm / z0, X: xOhm / z0}, true
}

// DenormalizeZ 将归一化 Z 乘以 z0。
func DenormalizeZ(z Z, z0 float64) (rOhm, xOhm float64) {
	if z0 <= 0 {
		return math.NaN(), math.NaN()
	}
	return z.R * z0, z.X * z0
}

// ZFromReflectCoeff 由 |Γ| 与相位（弧度，自 +Re 逆时针）映射到 Z。
func ZFromReflectCoeff(mag, phaseRad float64) Z {
	if mag < 0 {
		mag = 0
	}
	return At(phaseRad, mag).Z()
}

// GammaMagFromVSWR 由驻波比（≥1）推出 |Γ|。
func GammaMagFromVSWR(vswr float64) (float64, bool) {
	if vswr < 1 || math.IsInf(vswr, 1) {
		if math.IsInf(vswr, 1) {
			return 1, true
		}
		return 0, false
	}
	return (vswr - 1) / (vswr + 1), true
}

// ZFromVSWRPhase 在仪器只报告幅度时，由 VSWR 与反射相位构造 Z。
func ZFromVSWRPhase(vswr, phaseRad float64) (Z, bool) {
	mag, ok := GammaMagFromVSWR(vswr)
	if !ok {
		return Z{}, false
	}
	z := ZFromReflectCoeff(mag, phaseRad)
	return z, ValidLoadZ(z) || InsideUnitDisk(z)
}

// GammaMagFromPowerRatio 由反射功率与入射功率（瓦特线性值）求 |Γ|。
// 比值不得超过 1；pFwd 必须为正。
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

// WattsFromDBm 将 dBm 转为线性瓦特。
func WattsFromDBm(dBm float64) float64 {
	if !matchFinite(dBm) {
		return math.NaN()
	}
	return math.Pow(10, dBm/10) / 1000
}

// ZFromForwardReflectWatts 由正向/反射功率、反射相位（弧度）与参考 z0（欧姆）
// 构造归一化 Z。相位须来自测向或桥路测量；仅靠功率只能确定 |Γ|。
func ZFromForwardReflectWatts(pFwd, pRef, phaseRad, z0 float64) (Z, bool) {
	mag, ok := GammaMagFromPowerRatio(pRef, pFwd)
	if !ok {
		return Z{}, false
	}
	z := ZFromReflectCoeff(mag, phaseRad)
	if z0 > 0 {
		// z 已在图表平面上归一化；z0 供调用方用 DenormalizeZ 显示物理欧姆。
		_ = z0
	}
	return z, InsideUnitDisk(z) && z.R > 0
}

// ZFromForwardReflectDBm 是 ZFromForwardReflectWatts 的 dBm 形式。
func ZFromForwardReflectDBm(pFwdDBm, pRefDBm, phaseRad, z0 float64) (Z, bool) {
	return ZFromForwardReflectWatts(WattsFromDBm(pFwdDBm), WattsFromDBm(pRefDBm), phaseRad, z0)
}

// SweepTrace 构造沿频率渐变色、带方向箭头的迹线。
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
