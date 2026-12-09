package smithchart

import "math"

// Z 是图表所存的阻抗，单位与系统一致：R 为电阻、X 为电抗，
// 均已除以参考阻抗（多数馈线为 50 Ω）。参考值由调用方决定，归一化亦由调用方完成。
type Z struct {
	R, X float64
}

// Gamma 是图表平面上的点：反射系数的实部与虚部，位于半径为一、
// 圆心为匹配负载的圆盘内。坐标轴向右、向上，与纸质图一致；
// 窗口 y 向下增长，由视图翻转。
type Gamma struct {
	Re, Im float64
}

// FromZ 由阻抗求反射系数：(z − 1) / (z + 1)。
//
// 电阻为负则落在圆盘外，无被动器件对应，保持原样：
// 调用方应审视的读数不是可绘制的位置，视图会略去该点，
// 而非将其推到边缘并当作已测得。
func FromZ(z Z) Gamma {
	d := (z.R+1)*(z.R+1) + z.X*z.X
	if d == 0 {
		// z 为 −1 时映射无余地：波全部返回，方向未定义。
		return Gamma{Re: -1}
	}
	return Gamma{
		Re: (z.R*z.R + z.X*z.X - 1) / d,
		Im: 2 * z.X / d,
	}
}

// Z 由图表上的点求阻抗：(1 + Γ) / (1 − Γ)。圆盘右缘为开路，
// 答案两部分皆超出数值范围，故返回无穷大而非可读作测量的数字。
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

// Magnitude 为 |Γ|，即回波所占比例。
func (g Gamma) Magnitude() float64 { return math.Hypot(g.Re, g.Im) }

// Angle 为反射系数相位（弧度），范围 −π 到 π，
// 读法与圆边外刻度一致：自右缘起逆时针朝顶。
// 圆心无相位，返回零。
func (g Gamma) Angle() float64 { return math.Atan2(g.Im, g.Re) }

// Inside 判断该点是否在图表圆盘内，即一切被动阻抗所在处。
// 盘外点来自负电阻，无可绘制内容。
func (g Gamma) Inside() bool { return g.Magnitude() <= 1 }

// At 由该幅度、该相位（弧度，自右缘逆时针，同 Angle）得到圆盘上的点。
func At(angle, magnitude float64) Gamma {
	return Gamma{
		Re: magnitude * math.Cos(angle),
		Im: magnitude * math.Sin(angle),
	}
}

// VSWR 为该点对应的驻波比：匹配时为 1，圆盘边缘为无穷大（全反射）。
func (g Gamma) VSWR() float64 {
	m := g.Magnitude()
	if m >= 1 {
		return math.Inf(1)
	}
	return (1 + m) / (1 - m)
}

// ReturnLossDB 以 dB 表示回波大小，读法同仪器：数值越大回波越小，
// 匹配时趋无穷，短路时为零。
func (g Gamma) ReturnLossDB() float64 {
	m := g.Magnitude()
	if m <= 0 {
		return math.Inf(1)
	}
	return -20 * math.Log10(m)
}

// WavelengthsToGenerator 为圆边外刻度在该点的读数：
// 沿传输线向发生器方向回溯多少波长，才得到该相位的反射。
// 半波长使平面转一圈，刻度 0 到 0.5 后重复；顺时针增大，
// 因向发生器行走使系数反向转；自左缘短路端起计，零长度支节为零。
func WavelengthsToGenerator(g Gamma) float64 {
	return wrapHalf(0.25 - g.Angle()/(4*math.Pi))
}

// WavelengthsToLoad 为同一圈数字反向阅读的读数，
// 即纸质图第二列：同一起点、反向累加，两点之和恒为半波长。
func WavelengthsToLoad(g Gamma) float64 {
	return wrapHalf(0.5 - WavelengthsToGenerator(g))
}

// wrapHalf 将波长份额折入刻度自身的 0 到 0.5，即图表所能表达的全程。
func wrapHalf(v float64) float64 {
	const half = 0.5
	return math.Mod(math.Mod(v, half)+half, half)
}
