package tmaitools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件把 IPC-2221 那条曲线反过来问：板子已经画了 12 mil，它带得了几安？
//
// 走线宽度那一件是给新板挑线宽的，这里对的是既有板与制板厂回货的那份工艺文件——两个方向
// 用的是同一条式子，所以系数、截面积与铜厚全都借过来，只有「先知道什么」换了。两处各写一份
// 曲线迟早会算出两个答案，那比没有答案更糟。
//
// 线宽那一格吃「数字加单位」：这一件最常发生的输入正是制板厂那句「最小线宽 0.2 mm」，
// 让人先换算再打进来等于没省。换算借板上单位那一件的 boardMil。

// TraceAmpsToolOptions 是线宽反查载流那一件的说法位。
type TraceAmpsToolOptions struct {
	// Width 是那一格线宽的标题，Rise、Copper、Layers 是三排钮的标题。
	// 钮上的 10/20/30 °C 与 0.5/1/2/3 oz 是数与型号，不在说法位里。
	Width, Rise, Copper, Layers string
	// External 与 Internal 是层那两颗钮的脸，与走线宽度那一件同字同意。
	External, Internal string
	// Amps 是这条线带得了的电流，Area 是它的截面，两行 Width 是同一条线的两种单位。
	Amps, Area, WidthMil, WidthMM string
	// Copy 是每行末尾那颗钮的字，Bad 是「这一格读不出一个长度」。
	Copy, Bad string
	// Hint 是那句「曲线是起点不是认证」的交代，整句由宿主给，留空就不画。
	Hint string
}

// TraceAmpsTool 按 IPC-2221 把一条已经画好的走线读成它能带的电流。
//
// 四个数归宿主：线宽是这张板子的既成事实，另外三个是工艺与允许发热的额度，换一页都该还在。
// 四行读数全是现算的，不回写线宽那一格——框里写着「0.38」时把它改成「14.96」是把人
// 从制板厂抄来的那一位数抹掉。
func TraceAmpsTool(label string, width *float64, rise, copper, layer *int, o TraceAmpsToolOptions) ui.Element {
	if label == "" || width == nil || rise == nil || copper == nil || layer == nil {
		panic(fmt.Sprintf("tmaitools: TraceAmpsTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Width, "Trace width (mil or mm)")
	word(&o.Rise, "Rise (°C)")
	word(&o.Copper, "Copper (oz)")
	word(&o.Layers, "Layer")
	word(&o.External, "External")
	word(&o.Internal, "Internal")
	word(&o.Amps, "Current capacity")
	word(&o.Area, "Trace area")
	word(&o.WidthMil, "Width (mil)")
	word(&o.WidthMM, "Width (mm)")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a length (15mil, 0.38mm, 2oz)")

	*rise = trRiseOf(*rise)
	*copper = clampTo(*copper, len(trOzMil), 1)
	*layer = trLayerOf(*layer)
	mil := kit.MirrorPtr(width)
	heat := kit.MirrorPtr(rise)
	oz := kit.MirrorPtr(copper)
	side := kit.MirrorPtr(layer)
	widthT := ui.NewSignal(numEcho(*width))
	bad := ui.NewSignal("")

	// note 与板上单位那件共用那一句判据：空草稿不算错（还没打字），认不出长度才报一句。
	note := func() { bad.Set(boardComplain(widthT.Peek(), o.Bad)) }
	// typeIn 与 hostIn 与走线宽度那件同一条口径：认得出一个长度才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。
	typeIn := func() {
		if got, err := boardMil(widthT.Peek()); err == nil {
			mil.Set(got)
		}
		note()
	}
	hostIn := func(v, _ float64) {
		if got, err := boardMil(widthT.Peek()); err != nil || got != v {
			widthT.Set(numEcho(v))
		}
		note()
	}
	ui.Watch(mil.Get, hostIn)
	// 三排钮不改那一格的线宽，只改这条线能散掉多少热：报错挂在草稿上，不跟着它们动。

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Width, func() { fieldText(widthT, o.Width).OnChange(typeIn) })
			face(o.Rise, func() {
				picker("tmaitools-amps-rise", trRiseWords, trRises, heat, func(n int) { heat.Set(trRiseOf(n)) })
			})
			face(o.Copper, func() {
				picker("tmaitools-amps-oz", trOzWords, trOzIdx, oz, func(n int) { oz.Set(n) })
			})
			face(o.Layers, func() {
				words := []string{o.External, o.Internal}
				picker("tmaitools-amps-layer", words, []int{0, 1}, side, func(n int) { side.Set(trLayerOf(n)) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 读不出线宽就四行一起撤：留一行上一档的安培数，比不留更容易让人以为这条线
			// 已经核对过了。门要问草稿而不是只问宿主——认不出的一串字会把宿主留在上一颗。
			ui.Show(func() bool { _, err := boardMil(widthT.Get()); return err == nil && aboveZero(mil.Get()) }, func() {
				// 截面 = 线宽 × 铜厚，它要算两遍（那一行本身、还有曲线吃的指数）。
				area := func() float64 { return mil.Get() * trOzOf(oz.Get()) }
				readout(o.WidthMil, func() string { return twoText(mil.Get()) + " mil" }, o.Copy)
				readout(o.WidthMM, func() string { return twoText(mil.Get()*0.0254) + " mm" }, o.Copy)
				readout(o.Area, func() string { return twoText(area()) + " mil²" }, o.Copy)
				readout(o.Amps, func() string {
					return siText(ipcAmps(area(), float64(heat.Get()), side.Get()), "A")
				}, o.Copy)
			})
		})
	})
	return root
}
