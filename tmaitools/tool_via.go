package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件问的是过孔带得了几安。
//
// 走线那件问「要多宽」，这里问的是另一头：一颗 0603 的接地过孔、一条从外层灌进内层的
// 电源通路，人手上只有「0.3 的孔、25 的镀铜」这两个数。做法是把那个铜筒沿轴向剪开摊平
// ——它就是一段宽 π·d、厚 t 的走线，于是 IPC-2221 那条曲线照用。这不是 IPC 认证过的算法，
// 但它与走线那件共用同一套系数，两页不会互相打脸。

// mm2ToMil2 是平方毫米到平方密耳的换算：1 mm = 39.37 mil，平方一下就是这一个数。
// 那条曲线是英标的，所以面积要换算过去算，算完再折回毫米报给人。
const mm2ToMil2 = 1550.0031

// vgRiseWords 是那四挡允许的温升。过孔埋在板子里，散热比外层走线差，
// 表上没人拿 100 °C 的温升报过孔——那一挡留给走线那件。
var vgRiseWords = []string{"10", "20", "30", "50"}

// vgRises 是宿主存的那四个度数本身。
var vgRises = []int{10, 20, 30, 50}

// vgRiseOf 把宿主的温升收成表里那四挡之一，认不得的退 10 °C（与走线那件同一头）。
func vgRiseOf(i int) int {
	for _, got := range vgRises {
		if got == i {
			return got
		}
	}
	return 10
}

// viaWidthMM 是摊平之后的宽度（毫米）：π 乘孔径。它是这一件最容易被抄走的一个数——
// 摊开就是「这段铜相当于多宽的一条线」，与走线那件可以直接对看。
func viaWidthMM(hole float64) float64 {
	if !aboveZero(hole) {
		return 0
	}
	return math.Pi * hole
}

// viaAreaMil 是孔壁的截面积（平方密耳）：周长乘镀层厚。孔径 0.3、镀层 25 µm 时是
// 36.5 平方密耳——比 1 A 那条走线要用的 16 还大，载流却差不多，因为筒壁埋在介质里散不出热。
func viaAreaMil(hole, plating float64) float64 {
	if !aboveZero(hole) || !aboveZero(plating) {
		return 0
	}
	return math.Pi * hole * plating / 1000 * mm2ToMil2
}

// viaAmps 是那一孔铜带得了几安：外层那一套系数，因为孔壁至少有一头露在空气中，
// 而且平面层通常会帮它把热带走——按内层算会把每个过孔都放大一倍。
func viaAmps(hole, plating float64, rise int) float64 {
	return ipcAmps(viaAreaMil(hole, plating), float64(rise), 0)
}

// viaComplain 把两格草稿换成宿主那一句：先问读不读得出数。空草稿不算错，那只是还没打字。
func viaComplain(hole, plating string, o ViaCurrentToolOptions) string {
	if blank(hole) || blank(plating) {
		return ""
	}
	for _, got := range []string{hole, plating} {
		if _, err := parseNum(got); err != nil {
			return o.Bad
		}
	}
	return ""
}

// ViaCurrentToolOptions 是过孔载流那一件的说法位。
type ViaCurrentToolOptions struct {
	// Hole 是成孔直径，Plating 是孔壁镀铜厚，Rise 是那一排温升钮的名字——
	// 单位写在这三个标题里，钮上的 10/20 是数，不在说法位里。
	Hole, Plating, Rise string
	// Width 是摊平之后的等效线宽，Area 是孔壁截面，Amps 是那一孔带得了几安。
	Width, Area, Amps string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。
	Copy, Bad string
	// Hint 是那句「这是把孔壁当走线估的」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ViaCurrentTool 按孔径与镀铜厚把一个过孔摊成等效线宽、截面与载流。
//
// 三个数归宿主：那是这张板子的既有工艺，换一页也该还在。三行读数全是现算的，
// 不回写任何一格——把算出来的载流填回电流那一格，等于让人拿极限当工作点。
func ViaCurrentTool(label string, hole, plating *float64, rise *int, o ViaCurrentToolOptions) ui.Element {
	if label == "" || hole == nil || plating == nil || rise == nil {
		panic(fmt.Sprintf("tmaitools: ViaCurrentTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Hole, "Hole (mm)")
	word(&o.Plating, "Plating (µm)")
	word(&o.Rise, "Rise (°C)")
	word(&o.Width, "Unrolled width")
	word(&o.Area, "Barrel area")
	word(&o.Amps, "Current capacity")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")

	*rise = vgRiseOf(*rise)
	bore := kit.MirrorPtr(hole)
	skin := kit.MirrorPtr(plating)
	heat := kit.MirrorPtr(rise)
	// 两格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	boreT := ui.NewSignal(numEcho(*hole))
	skinT := ui.NewSignal(numEcho(*plating))
	bad := ui.NewSignal("")

	note := func() { bad.Set(viaComplain(boreT.Peek(), skinT.Peek(), o)) }
	// typeIn 与 hostIn 与压降、额定那几件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。两格读法相同，都是正数。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64]) func() {
		return func() {
			if got, err := parseNum(draft.Peek()); err == nil {
				num.Set(got)
			}
			note()
		}
	}
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64]) func(float64, float64) {
		return func(v, _ float64) {
			if got, err := parseNum(draft.Peek()); err != nil || got != v {
				draft.Set(numEcho(v))
			}
			note()
		}
	}
	ui.Watch(bore.Get, hostIn(boreT, bore))
	ui.Watch(skin.Get, hostIn(skinT, skin))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Hole, func() { fieldText(boreT, o.Hole).OnChange(typeIn(boreT, bore)) })
			face(o.Plating, func() { fieldText(skinT, o.Plating).OnChange(typeIn(skinT, skin)) })
			face(o.Rise, func() {
				picker("tmaitools-via-rise", vgRiseWords, vgRises, heat, func(n int) { heat.Set(vgRiseOf(n)) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就三行一起撤掉：留一行「0 A」比不留更让人以为这个孔不能过电流。
			ui.Show(func() bool { return aboveZero(bore.Get()) && aboveZero(skin.Get()) }, func() {
				// 截面要算两遍（那一行本身、载流用的曲线），包成闭包才每行都从信号现问。
				area := func() float64 { return viaAreaMil(bore.Get(), skin.Get()) }
				readout(o.Width, func() string { return twoText(viaWidthMM(bore.Get())) + " mm" }, o.Copy)
				readout(o.Area, func() string { return twoText(area()) + " mil²" }, o.Copy)
				readout(o.Amps, func() string {
					return siText(viaAmps(bore.Get(), skin.Get(), heat.Get()), "A")
				}, o.Copy)
			})
		})
	})
	return root
}
