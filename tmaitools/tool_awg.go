package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件把 AWG 号摊成线径、截面、圆密耳与每米的电阻，另给一挡最接近的公制截面。
//
// 压降那件要的是截面而不是号：手上只有「这段线是 14 号」的人，得先把号换成 mm² 才
// 进得去那道算式。所以这一件只报几何与电阻——线规表上那几列本来就全是 AWG 定义的
// 推论，一个公式给得出，不必抄表，抄表反而要问「你那张表按哪个温度算的」。

// awgSizes 是那十一档常见的线规号，从细到粗。宿主存的就是这些号本身。
var awgSizes = []int{26, 24, 22, 20, 18, 16, 14, 12, 10, 8, 6}

// awgWords 是同一批号的字面。它们是型号，两桌写的是同一串，所以不过译法钩子
// （与 0402/0603、E6/E12/E24 同一条口径）。
var awgWords = []string{"26", "24", "22", "20", "18", "16", "14", "12", "10", "8", "6"}

// metricSizes 是 IEC 60228 那一列 preferred 截面（平方毫米），就近报一挡用。
var metricSizes = []float64{0.2, 0.3, 0.5, 0.75, 1, 1.5, 2.5, 4, 6, 10, 16, 25}

// awgSnap 把宿主的号收成表里那十一档之一。两档同样近时报粗的那一档：买错一寸
// 宁可买粗，细了是发热，粗了只是贵（与各件对越界值的宽容同一条口径）。
func awgSnap(n int) int {
	best := awgSizes[0]
	for _, got := range awgSizes[1:] {
		if math.Abs(float64(got-n)) < math.Abs(float64(best-n))-1e-9 ||
			(math.Abs(float64(got-n)) <= math.Abs(float64(best-n))+1e-9 && got < best) {
			best = got
		}
	}
	return best
}

// awgDiameter 是号对应的线径（毫米）：d = 0.127 mm × 92^((36 − n)/39)。
//
// 那一个是 36 号恰好等于 0.127 mm 的定义值，39 是「差 39 号直径正好十倍」——
// 整个 AWG 就这一句话，剩下几列全是它的推论。
func awgDiameter(n int) float64 {
	return 0.127 * math.Pow(92, float64(36-n)/39)
}

// awgArea 是截面积（平方毫米）。
func awgArea(n int) float64 {
	d := awgDiameter(n)
	return math.Pi / 4 * d * d
}

// awgMils 是圆密耳，故意按「直径（密耳）的平方」算而不是把平方毫米换算过去：不带 π
// 正是这个单位存在的理由，14 号因此报成 4.11 kcmil，与线规表上那一列对得上。
func awgMils(n int) float64 {
	d := awgDiameter(n) / 0.0254
	return d * d
}

// awgPerMetre 是每米的铜阻（欧姆）：ρ 除以截面。20 °C 的退火铜，与压降那件同一个数。
func awgPerMetre(n int) float64 {
	return cuRho / awgArea(n)
}

// awgMetric 就近取公制那一列里最接近的一挡，两挡同样近时报粗的那一挡（同 awgSnap）。
func awgMetric(area float64) float64 {
	best := metricSizes[0]
	for _, got := range metricSizes[1:] {
		if math.Abs(got-area) < math.Abs(best-area)-1e-9 ||
			(math.Abs(got-area) <= math.Abs(best-area)+1e-9 && got > best) {
			best = got
		}
	}
	return best
}

// AwgToolOptions 是线规那一件的说法位。
type AwgToolOptions struct {
	// Sizes 是那一排号钮的名字；钮上的 26/24/22 是型号，不在说法位里。
	Sizes string
	// Diameter 是线径，Section 是截面，Mils 是圆密耳，PerMetre 是每米电阻，
	// Metric 是就近那一挡公制截面。
	Diameter, Section, Mils, PerMetre, Metric string
	// Copy 是每行末尾那颗钮的字。
	Copy string
	// Hint 是那句「按 20 °C 退火铜算」的交代，整句由宿主给，留空就不画。
	Hint string
}

// AwgTool 把宿主存的 AWG 号摊成线径、截面、圆密耳、每米电阻与就近的公制截面。
//
// 号归宿主：那是手上这张单的既有设置，换一页也该还在。五行读数全是现算的，
// 没有输入框，所以这一件也不会报错——认不得的号在 awgSnap 里就近收了。
func AwgTool(label string, awg *int, o AwgToolOptions) ui.Element {
	if label == "" || awg == nil {
		panic(fmt.Sprintf("tmaitools: AwgTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Sizes, "AWG size")
	word(&o.Diameter, "Wire diameter")
	word(&o.Section, "Cross section")
	word(&o.Mils, "Circular mils")
	word(&o.PerMetre, "Resistance per m")
	word(&o.Metric, "Nearest metric")
	word(&o.Copy, "Copy")

	*awg = awgSnap(*awg)
	sel := kit.MirrorPtr(awg)

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Sizes, func() {
				picker("tmaitools-awg-size", awgWords, awgSizes, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			// 每一行自己问信号：换号要五行一起跟上，抄成装配那一轮的数就冻在旧号上。
			dia := func() float64 { return awgDiameter(sel.Get()) }
			// 圆密耳与截面问的是同一块铜，但一个是英标表上的原名、一个是公制的人要读的数，
			// 所以两处各印各的，不由一处换算另一处。
			readout(o.Diameter, func() string { return twoText(dia()) + " mm" }, o.Copy)
			readout(o.Section, func() string { return twoText(awgArea(sel.Get())) + " mm²" }, o.Copy)
			readout(o.Mils, func() string { return siText(awgMils(sel.Get()), "cmil") }, o.Copy)
			readout(o.PerMetre, func() string { return siText(awgPerMetre(sel.Get()), "Ω") }, o.Copy)
			readout(o.Metric, func() string {
				return twoText(awgMetric(awgArea(sel.Get()))) + " mm²"
			}, o.Copy)
		})
	})
	return root
}
