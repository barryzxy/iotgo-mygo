package smithchart

import (
	"math"
	"strconv"
	"strings"
)

// 图表所写数字自成一套；减号与无穷大符号即其读数所用。
const (
	minus    = "−"
	plus     = "+"
	infinity = "∞"
	unknown  = "—"
)

// figure 按给定小数位写读数，并用图表自带的减号。
// 小到该精度下为零的数写为 0，与舍去方向无关。
func figure(v float64, decimals int) string {
	if math.Abs(v) < math.Pow(10, -float64(decimals))/2 {
		v = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	return strings.Replace(s, "-", minus, 1)
}

// formatValue 写网格上的一个标号，不带尾随零：环为 0.2 与 5，而非 0.20 与 5.00。
func formatValue(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'g', -1, 64), "-", minus, 1)
}

// FormatZ 将阻抗写成图表读数样式：电抗单独带符号，
// 电容性读作 1.92 − j0.34，而非数字中间的减号。
// 圆盘右缘为开路，不测电阻，并如实写出。
// 应用在圆盘旁写同一读数时也用它，以免两处说法不一。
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

// FormatGamma 将反射系数写成读数第二行：回波大小与相位。
// 圆心无相位，只写幅度。
func FormatGamma(g Gamma) string {
	m := figure(g.Magnitude(), 2)
	if g.Magnitude() == 0 {
		return "|Γ| " + m
	}
	return "|Γ| " + m + " ∠ " + figure(g.Angle()*180/math.Pi, 1) + "°"
}

// FormatZOhms 在参考 z0（欧姆）下将归一化 Z 写成物理 R+jX。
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

// FormatVSWR 在 g 处写驻波比。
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

// FormatReturnLoss 按仪器标注方式写回波损耗（dB）。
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

// FormatWavelengths 用图表自带的减号写圆边标度读数。
func FormatWavelengths(v float64) string {
	if math.IsNaN(v) {
		return unknown
	}
	return figure(v, 3)
}

// FormatReferenceZ0 写图表参考阻抗标题。
func FormatReferenceZ0(z0 float64) string {
	if z0 <= 0 || math.IsNaN(z0) {
		return unknown
	}
	return "Z\u2080 = " + figure(z0, 0) + " \u03a9"
}
