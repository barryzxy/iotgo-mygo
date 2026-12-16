package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件按 IPC-2221 的曲线问「这条走线要多宽」。
//
// 规则本身只是那条经验曲线的代数化：截面积由电流与允许的温升定，宽度再由铜厚除出来。
// 外层与内层差一倍——埋在介质里的铜散不出热，同一股电流要的宽度接近两倍，所以那一挡
// 必须让宿主挑，不能默认。温升也一样：10 °C 与 100 °C 之间差着几十倍的截面积，
// 报「这条要多宽」而不说按几度算的，等于没报。

// ipcK 是 IPC-2221 那两个系数：0 是外层，1 是内层。埋在介质中间的铜散不出热，
// 同一股电流因此要接近两倍的截面——那两个数是这条曲线唯一与层有关的量。
func ipcK(layer int) float64 {
	if layer == 1 {
		return 0.024
	}
	return 0.048
}

// ipcArea 由电流与温升反解出所需截面积（平方密耳）：A = (I / (k·ΔT^0.44))^(1/0.725)。
// 两数不高于零时报 0——那一挡面板本来就不画读数（与各件同一条口径）。
func ipcArea(amps, rise float64, layer int) float64 {
	if !aboveZero(amps) || !aboveZero(rise) {
		return 0
	}
	return math.Pow(amps/(ipcK(layer)*math.Pow(rise, 0.44)), 1/0.725)
}

// ipcAmps 是同一句话正着问：给定截面积与温升，这条导体带得了几安。过孔那件要的正是它。
func ipcAmps(areaMil, rise float64, layer int) float64 {
	if !aboveZero(areaMil) || !aboveZero(rise) {
		return 0
	}
	return ipcK(layer) * math.Pow(rise, 0.44) * math.Pow(areaMil, 0.725)
}

// clampTo 把宿主的档位下标收进表里：认不得的退到那一件最常见的那一挡
// （与各件对越界值的宽容同一条口径）。
func clampTo(i, n, def int) int {
	if i < 0 || i >= n {
		return def
	}
	return i
}

// trRiseWords 是那六挡允许的温升。它们是数与单位，两桌写的是同一串，所以不过译法钩子。
var trRiseWords = []string{"10", "20", "30", "50", "70", "100"}

// trRises 是宿主存的那六个度数本身——温升是个物理量，不像封装那样只是个下标。
var trRises = []int{10, 20, 30, 50, 70, 100}

// trOzWords 是那四挡铜厚（oz/ft²）。同样是型号级的数，不过钩子。
var trOzWords = []string{"0.5", "1", "2", "3"}

// trOzIdx 是宿主存的下标本身：picker 要一张 []int，而 0.5 oz 摊成整数会先被取整一次。
var trOzIdx = []int{0, 1, 2, 3}

// trOzMil 是与 trOzWords 同序的铜厚（密耳）。1 oz 那档是 1.37 mil，也就是 35 µm 那一层电解铜。
var trOzMil = []float64{0.685, 1.37, 2.74, 4.11}

// trOzOf 读那一挡铜有多厚（密耳）。
func trOzOf(i int) float64 { return trOzMil[clampTo(i, len(trOzMil), 1)] }

// trLayerOf 把宿主的层号收成 0 与 1：除了外层与内层，这条曲线没有第三种说法。
func trLayerOf(i int) int {
	if i == 1 {
		return 1
	}
	return 0
}

// trRiseOf 把宿主的温升收成表里那六挡之一，认不得的退 10 °C——那是最保守的一挡，
// 也就是把走线算粗而不是算细（越界值宁可退到安全的那一头）。
func trRiseOf(i int) int {
	for _, got := range trRises {
		if got == i {
			return got
		}
	}
	return 10
}

// trWidthMil 是把那块铜摊成多宽（密耳）：截面积除以铜厚。
func trWidthMil(areaMil, ozMil float64) float64 {
	if !aboveZero(areaMil) || !aboveZero(ozMil) {
		return 0
	}
	return areaMil / ozMil
}

// traceComplain 把那一格草稿换成宿主那一句：先问读不读得出数。空草稿不算错，那只是还没打字。
func traceComplain(amps string, o TraceWidthToolOptions) string {
	if blank(amps) {
		return ""
	}
	if _, err := parseNum(amps); err != nil {
		return o.Bad
	}
	return ""
}

// TraceWidthToolOptions 是走线载流那一件的说法位。
type TraceWidthToolOptions struct {
	// Amps 是要带的电流，Rise 是那一排温升钮的名字，Copper 是那一排铜厚钮的名字，
	// Layers 是外层/内层那一排的名字——钮上的 10/20/0.5/1 是数与型号，不在说法位里。
	Amps, Rise, Copper, Layers string
	// External 与 Internal 是层那两颗钮的脸，是这一件唯一要翻译的钮字。
	External, Internal string
	// Area 是算出来的截面积，WidthMil 与 WidthMM 是同一条线宽的两种单位。
	Area, WidthMil, WidthMM string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。
	Copy, Bad string
	// Hint 是那句「IPC-2221 是经验曲线、不是认证」的交代，整句由宿主给，留空就不画。
	Hint string
}

// TraceWidthTool 按 IPC-2221 把电流与温升摊成所需截面积与线宽。
//
// 四个数归宿主：那是这张板子的既有设置，换一页也该还在。三行读数全是现算的，
// 不回写任何一格——把线宽填回电流那一格，等于让人拿规则的下限当设计。
func TraceWidthTool(label string, amps *float64, rise, copper, layer *int, o TraceWidthToolOptions) ui.Element {
	if label == "" || amps == nil || rise == nil || copper == nil || layer == nil {
		panic(fmt.Sprintf("tmaitools: TraceWidthTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Amps, "Current (A)")
	word(&o.Rise, "Rise (°C)")
	word(&o.Copper, "Copper (oz)")
	word(&o.Layers, "Layer")
	word(&o.External, "External")
	word(&o.Internal, "Internal")
	word(&o.Area, "Trace area")
	word(&o.WidthMil, "Width (mil)")
	word(&o.WidthMM, "Width (mm)")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")

	*rise = trRiseOf(*rise)
	*copper = clampTo(*copper, len(trOzMil), 1)
	*layer = trLayerOf(*layer)
	cur := kit.MirrorPtr(amps)
	heat := kit.MirrorPtr(rise)
	oz := kit.MirrorPtr(copper)
	side := kit.MirrorPtr(layer)
	curT := ui.NewSignal(numEcho(*amps))
	bad := ui.NewSignal("")

	note := func() { bad.Set(traceComplain(curT.Peek(), o)) }
	// typeIn 与 hostIn 与额定那件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。
	typeIn := func() {
		if got, err := parseNum(curT.Peek()); err == nil {
			cur.Set(got)
		}
		note()
	}
	hostIn := func(v, _ float64) {
		if got, err := parseNum(curT.Peek()); err != nil || got != v {
			curT.Set(numEcho(v))
		}
		note()
	}
	ui.Watch(cur.Get, hostIn)
	// 三排钮不改那一格的电流，只改这块铜要多大：那一句报错挂在草稿上，不跟着它们动。

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Amps, func() { fieldText(curT, o.Amps).OnChange(typeIn) })
			face(o.Rise, func() {
				picker("tmaitools-trace-rise", trRiseWords, trRises, heat, func(n int) { heat.Set(trRiseOf(n)) })
			})
			face(o.Copper, func() {
				picker("tmaitools-trace-oz", trOzWords, trOzIdx, oz, func(n int) { oz.Set(n) })
			})
			face(o.Layers, func() {
				words := []string{o.External, o.Internal}
				picker("tmaitools-trace-layer", words, []int{0, 1}, side, func(n int) { side.Set(trLayerOf(n)) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就三行一起撤掉：留一行「0 mil」比不留更让人以为这条可以随便画细。
			ui.Show(func() bool { return aboveZero(cur.Get()) }, func() {
				// 面积要算两遍（那一行本身、还有线宽用的除法），包成闭包才每行现问信号。
				a := func() float64 { return ipcArea(cur.Get(), float64(heat.Get()), side.Get()) }
				readout(o.Area, func() string { return twoText(a()) + " mil²" }, o.Copy)
				// 线宽是截面积除以铜厚：同样 16 平方密耳，1 oz 上是 11.9 mil，2 oz 上只要 6 mil。
				ozMil := func() float64 { return trOzOf(oz.Get()) }
				readout(o.WidthMil, func() string { return twoText(trWidthMil(a(), ozMil())) + " mil" }, o.Copy)
				readout(o.WidthMM, func() string {
					return twoText(trWidthMil(a(), ozMil())*0.0254) + " mm"
				}, o.Copy)
			})
		})
	})
	return root
}
