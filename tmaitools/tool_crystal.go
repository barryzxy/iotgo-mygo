package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是晶振的两颗负载电容：datasheet 写着它要 18 pF 的负载，板上还有几皮法杂散，
// 那么每颗到地该焊多大。
//
// 它真正的用处不在第一个数——2(Cl − Cs) 谁都会写，而在后三行：算出来 30 pF 而 E12 里
// 根本没有 30 这一档（那是 E24 的数），买得到的是 27 与 33，装上去实际负载就成了 16.5 或
// 20.5 pF，与 datasheet 差的那一截正是频率牵引的来源。只报第一个数的计算器把人推到
// 「算对了却买不到」那一步就撒手了，这一件要把那一步也走完。
//
// 档位表借限流与取档那两件的：E6/E12/E24 是同一张表，三处各留一份迟早会被改得不一样。

// cryEach 是每颗到地的那一个数：两颗串联着看进晶振，所以要的两倍。
//
// 没高过杂散时报错而不是给一个负数——Cl 小于 Cs 意味着那块板杂散太大（或 datasheet 抄错），
// 要改的是布线，不是让工具替人算出一颗买不到的负电容。
func cryEach(load, stray float64) float64 {
	if !aboveZero(load) || !aboveZero(stray) || load <= stray {
		return math.NaN()
	}
	return 2 * (load - stray)
}

// cryLoad 反过来问：装了这颗 c 之后，晶振实际看到的负载是几皮法。
//
// 串联一半再加杂散——那是这一件想让人记住的关系式，也是第四行「差了多少」的来处。
// 读不出的那颗回 NaN：0 pF 是一个可能的答案（没焊），拿它当「没答案」会读出一句假话。
func cryLoad(c, stray float64) float64 {
	if !aboveZero(c) || !aboveZero(stray) {
		return math.NaN()
	}
	return c/2 + stray
}

// capText 把皮法数写成带前缀的电容：siText 收的是法拉，而这一件全程按 pF 记账，
// 换算法拉会让人在「30」与「3e-11」之间多错一次小数点。
//
// NaN 留一个破折号而不是「0 F」：那说的是没填，不是真的没有电容。
func capText(pF float64) string {
	if math.IsNaN(pF) {
		return "—"
	}
	return siText(pF*1e-12, "F")
}

// cryDiff 写「装上去之后比 datasheet 差了几皮法」。带符号：少一皮法与多一皮法把频率往
// 两个方向拉，抹成绝对值就等于把这一行最该说的话咽了。
func cryDiff(load, stray, std float64) string {
	got := cryLoad(std, stray)
	if math.IsNaN(got) || math.IsNaN(load) {
		return "—"
	}
	// 取到的正好就是那颗时写「±0 pF」：让 siText 去印零会落到末行得出「0 F」，
	// 那看着像量不出差值，而实情是这一档根本不用改。
	if math.Abs(got-load) < 0.005 {
		return "±0 pF"
	}
	return siText((got-load)*1e-12, "F")
}

// cryComplain 把两格草稿换成宿主那两句话之一：先问读不读得出数，再问 Cl 高没高过杂散。
//
// 顺序不能反：「1,8」那串才打一半时可能读成 0，这时候说「没高过杂散」是把人往板子上支走，
// 而该说的只有「这格读不出一个数」。空格不算错——那只是一格还没打字。
func cryComplain(load, stray string, o CrystalToolOptions) string {
	if blank(load) || blank(stray) {
		return ""
	}
	a, err := parseNum(load)
	if err != nil {
		return o.Bad
	}
	b, err := parseNum(stray)
	if err != nil {
		return o.Bad
	}
	if math.IsNaN(cryEach(a, b)) {
		return o.Under
	}
	return ""
}

// CrystalToolOptions 是晶振负载电容那一件的说法位。
type CrystalToolOptions struct {
	// Load 与 Stray 是两格输入的标题（pF 写在标题里，框里只放数字）。Series 与三颗
	// E 档钮沿用限流、取档那两件已有的说法，这里不再另立同义词。
	Load, Stray, Series, E6, E12, E24 string
	// Each 是要焊的那两颗，Standard 是档位里取到的那颗，Actual 是装上后的实际负载，
	// Off 是它比 datasheet 差了几皮法。四行都是现算的读数。
	Each, Standard, Actual, Off string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，
	// Under 是「读得出来，但 Cl 没高过杂散」——前者改框里的字，后者改布线。
	Copy, Bad, Under string
	// Hint 是那句「杂散是估的、材质要 NP0」的交代，整句由宿主给，留空就不画。
	Hint string
}

// CrystalTool 按 datasheet 的负载电容与板上杂散算两颗负载电容，并报出买得到的那档实际
// 会给到几皮法。
//
// 两个数与档位都归宿主：Cl 是晶振 datasheet 上那一行，Cs 是这块板的布线，都不是这一件
// 能替人定的。四行读数全是现算的，绝不回写输入格——把「33」塞回 Cl 那一格，人下一轮就
// 再也看不出自己要的其实是 18 pF。
func CrystalTool(label string, load, stray *float64, series *int, o CrystalToolOptions) ui.Element {
	if label == "" || load == nil || stray == nil || series == nil {
		panic(fmt.Sprintf("tmaitools: CrystalTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Load, "Load capacitance (pF)")
	word(&o.Stray, "Stray capacitance (pF)")
	word(&o.Series, "Series")
	word(&o.E6, "E6")
	word(&o.E12, "E12")
	word(&o.E24, "E24")
	word(&o.Each, "Each to ground")
	word(&o.Standard, "Standard")
	word(&o.Actual, "Actual Cl")
	word(&o.Off, "Off target")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Under, "Cl is not above the stray capacitance")

	cl := kit.MirrorPtr(load)
	cst := kit.MirrorPtr(stray)
	// 档位与限流、取档那两件同一个数：人在一处挑了 E24，换一页不该又退回 E12。
	// 夹在镜像之前——先建信号再改宿主那份，两边就会带着一个没人画的差值开机。
	*series = ledSeriesClamp(*series)
	sel := kit.MirrorPtr(series)
	// 两格草稿是本件自己的态：打到「1,」还差后半截时不该把上一轮的 30 pF 冲掉。
	clT := ui.NewSignal(numEcho(*load))
	csT := ui.NewSignal(numEcho(*stray))
	bad := ui.NewSignal("")

	note := func() { bad.Set(cryComplain(clT.Peek(), csT.Peek(), o)) }
	// typeIn 与 hostIn 与结温、限流那几件同一条口径：认得出一个数才写宿主，认不出只报
	// 一句，把人刚敲到一半的那串字留着；宿主在别处改了值才把规范形态写回框里。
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
	ui.Watch(cl.Get, hostIn(clT, cl))
	ui.Watch(cst.Get, hostIn(csT, cst))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Load, func() { fieldText(clT, o.Load).OnChange(typeIn(clT, cl)) })
			face(o.Stray, func() { fieldText(csT, o.Stray).OnChange(typeIn(csT, cst)) })
			face(o.Series, func() {
				picker("tmaitools-crystal-series", []string{o.E6, o.E12, o.E24},
					[]int{6, 12, 24}, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留一行上一轮的皮法数比不留更让人以为自己那格填对了
			// ——「0」那串敲进去时宿主仍是 18，只问宿主就看不出框里已经变了。
			ui.Show(func() bool { return !math.IsNaN(cryEach(cl.Get(), cst.Get())) }, func() {
				// 每颗要算两遍（它自己、还有取档要用的那个数），但它不是跨帧的态：存成变量
				// 会在装配那一轮冻住，包成闭包才每行都从信号现问（与结温那件同一口径）。
				each := func() float64 { return cryEach(cl.Get(), cst.Get()) }
				std := func() float64 {
					return esNearest(ledTable(ledSeriesClamp(sel.Get())), each())
				}
				readout(o.Each, func() string { return capText(each()) }, o.Copy)
				readout(o.Standard, func() string { return capText(std()) }, o.Copy)
				readout(o.Actual, func() string { return capText(cryLoad(std(), cst.Get())) }, o.Copy)
				readout(o.Off, func() string { return cryDiff(cl.Get(), cst.Get(), std()) }, o.Copy)
			})
		})
	})
	return root
}
