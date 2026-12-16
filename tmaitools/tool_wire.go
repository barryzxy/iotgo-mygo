package tmaitools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算一段铜线吃掉多少伏、烧掉多少瓦。
//
// 线规那件报的是每米的电阻，但真要决定「1.5 平方够不够」的人还得多算两步：来回是两根、
// 压降要乘电流、占比要除供电。把这三步摆在一格里，是因为它们正是现场最容易省掉的那三步——
// 省掉的结果是量到负载上只剩八伏，然后怀疑电源。

// cuRho 是 20 °C 退火铜的电阻率，写成电工常用的那个形态：0.017241 Ω·mm² 每米。
// 线规那件的每米电阻与这一件的回路电阻共用这一个数，两页说的必须是同一块铜。
const cuRho = 0.017241

// wireLoop 是回路总长（米）：一来一回两根，只按单程算会得到一半的压降。
func wireLoop(metres float64) float64 {
	if !aboveZero(metres) {
		return 0
	}
	return 2 * metres
}

// wireOhms 是那段线的回路电阻：ρ 乘长度除以截面。
func wireOhms(metres, area float64) float64 {
	loop := wireLoop(metres)
	if loop == 0 || !aboveZero(area) {
		return 0
	}
	return cuRho * loop / area
}

// wireDrop 是线上的压降：U = IR。
func wireDrop(amps, ohms float64) float64 {
	if !aboveZero(amps) || ohms <= 0 {
		return 0
	}
	return amps * ohms
}

// wireShare 是压降占供电的几成。它是这一件真正被拿去比的那个数——三还是十，
// 决定的是要不要换粗线，而不是那 1.15 V 本身。
func wireShare(drop, supply float64) float64 {
	if !aboveZero(supply) || drop < 0 {
		return 0
	}
	return drop / supply * 100
}

// wireLoss 是那段线烧掉的功率：P = I²R。它不等于负载拿到的功率，正是「线粗了有什么用」
// 的那一句话——十安十六米，光线上就白丢几十瓦。
func wireLoss(amps, ohms float64) float64 {
	if !aboveZero(amps) || ohms <= 0 {
		return 0
	}
	return amps * amps * ohms
}

// wireComplain 把四格草稿换成宿主那一句：先问读不读得出数。空草稿不算错，那只是还没打字。
func wireComplain(amps, metres, area, supply string, o WireDropToolOptions) string {
	if blank(amps) || blank(metres) || blank(area) || blank(supply) {
		return ""
	}
	for _, got := range []string{amps, metres, area, supply} {
		if _, err := parseNum(got); err != nil {
			return o.Bad
		}
	}
	return ""
}

// WireDropToolOptions 是铜线压降那一件的说法位。
type WireDropToolOptions struct {
	// Amps 是负载电流，Length 是单程米数，Area 是导体截面，Supply 是源端电压——
	// 单位都写在这四个标题里，框里只放数字。
	Amps, Length, Area, Supply string
	// Loop 是来回两根的总电阻，Drop 是线上掉的电压，Share 是它占供电几成，
	// Loss 是线上烧掉的功率。
	Loop, Drop, Share, Loss string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。
	Copy, Bad string
	// Hint 是那句「按 20 °C 铜算、常见口径是压降不超过 5 %」的交代，整句由宿主给。
	Hint string
}

// WireDropTool 按电流、米数与截面算回路的电阻、压降、占比与损耗。
//
// 四个数归宿主：那是这条线路的既有参数，换一页也该还在。四行读数全是现算的，
// 不回写任何一格——把线上掉的伏数填回供电那一格，等于让人拿负载端当源端。
func WireDropTool(label string, amps, metres, area, supply *float64, o WireDropToolOptions) ui.Element {
	if label == "" || amps == nil || metres == nil || area == nil || supply == nil {
		panic(fmt.Sprintf("tmaitools: WireDropTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Amps, "Current (A)")
	word(&o.Length, "Length (m)")
	word(&o.Area, "Cross section (mm²)")
	word(&o.Supply, "Supply (V)")
	word(&o.Loop, "Loop resistance")
	word(&o.Drop, "Voltage drop")
	word(&o.Share, "Share of supply")
	word(&o.Loss, "Power lost")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")

	cur, run, sec, src := kit.MirrorPtr(amps), kit.MirrorPtr(metres), kit.MirrorPtr(area), kit.MirrorPtr(supply)
	// 四格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	curT := ui.NewSignal(numEcho(*amps))
	runD := ui.NewSignal(numEcho(*metres))
	secT := ui.NewSignal(numEcho(*area))
	srcT := ui.NewSignal(numEcho(*supply))
	bad := ui.NewSignal("")

	note := func() { bad.Set(wireComplain(curT.Peek(), runD.Peek(), secT.Peek(), srcT.Peek(), o)) }
	// typeIn 与 hostIn 与限流、额定那几件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。四格读法相同，所以不必像额定那件分两种解析。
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
	ui.Watch(cur.Get, hostIn(curT, cur))
	ui.Watch(run.Get, hostIn(runD, run))
	ui.Watch(sec.Get, hostIn(secT, sec))
	ui.Watch(src.Get, hostIn(srcT, src))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Amps, func() { fieldText(curT, o.Amps).OnChange(typeIn(curT, cur)) })
			face(o.Length, func() { fieldText(runD, o.Length).OnChange(typeIn(runD, run)) })
			face(o.Area, func() { fieldText(secT, o.Area).OnChange(typeIn(secT, sec)) })
			face(o.Supply, func() { fieldText(srcT, o.Supply).OnChange(typeIn(srcT, src)) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留一行「0 V」比不留更让人以为这段线没有压降（与额定
			// 那件同一条口径）。四格在这里都必须 Get——改哪一格这四行都得重算。
			ui.Show(func() bool {
				return aboveZero(cur.Get()) && aboveZero(run.Get()) && aboveZero(sec.Get()) && aboveZero(src.Get())
			}, func() {
				// 电阻要算三遍（那一行本身、压降、损耗），但它不是跨帧的态：存成变量会在
				// 装配那一轮冻住，包成闭包才每行都从信号现问。
				r := func() float64 { return wireOhms(run.Get(), sec.Get()) }
				drop := func() float64 { return wireDrop(cur.Get(), r()) }
				readout(o.Loop, func() string { return siText(r(), "Ω") }, o.Copy)
				readout(o.Drop, func() string { return siText(drop(), "V") }, o.Copy)
				readout(o.Share, func() string { return twoText(wireShare(drop(), src.Get())) + " %" }, o.Copy)
				readout(o.Loss, func() string { return siText(wireLoss(cur.Get(), r()), "W") }, o.Copy)
			})
		})
	})
	return root
}
