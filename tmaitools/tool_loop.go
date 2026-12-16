package tmaitools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是 4-20 mA 电流回路：变送器把工程量压进这 16 mA 里，0 mA 与 4 mA 是两件事——
// 前者是线断了，后者是量程的零点。正因如此这里的输入不挡零与负数（与限流、分压那两件相反）：
// 人要验的恰恰是「读到 0 mA 时该报什么」。

// loopZero 与 loopTop 是那 16 mA 的两端：4 mA 是量程零点，20 mA 是量程满点。
// loopLive 与 loopFull 是 NAMUR NE43 那两条判据：低于 3.6 mA 判断线，高于 21 mA 判超量程。
//
// 判据不取 4 与 20 这两个整数：真表在零点与满度上都留了余量（传感器漂移、导线压降），
// 一个 3.9 mA 的读数是「低得可疑」而不是「断了」。用整数值会把一堆正常表判成故障。
const (
	loopZero = 4.0
	loopTop  = 20.0
	loopLive = 3.6
	loopFull = 21.0
)

// parseSigned 读一个可正可负可零的数：空格剥掉、逗号按小数点收（同 parseNum），
// 但 0 与负数是合法输入——量程下限常是 -40 ℃，回路电流读到 0 正是这一件要解释的那件事。
// NaN 与 Inf 照挡：它们过得了 ParseFloat，却会把线性换算摊成一个说不清的读数。
func parseSigned(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	t = strings.ReplaceAll(t, ",", ".")
	if t == "" || t == "." || t == "-" {
		return 0, fmt.Errorf("tmaitools: no number")
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("tmaitools: %q is not a number", text)
	}
	return v, nil
}

// loopSpan 把回路电流读成量程百分比：4 mA 是 0 %，20 mA 是 100 %，两端都外推。
//
// 外推而不是裁到 0-100：现场看到的正是「-12 %」那种数，裁掉它就把断线说成了零点。
func loopSpan(mA float64) float64 { return (mA - loopZero) / (loopTop - loopZero) * 100 }

// loopValue 把量程百分比铺到工程量上。上下限相同时报错而不是给个 0：那一档要改的是量程
// 那两格（多半是把同一个数粘了两次），让工具替人算出一个不随电流变的常数毫无意义。
func loopValue(low, high, mA float64) (float64, error) {
	if high == low {
		return 0, fmt.Errorf("tmaitools: range low and high are the same")
	}
	return low + loopSpan(mA)/100*(high-low), nil
}

// loopVolts 是回路里那颗取样电阻两端的电压：250 Ω 配 4-20 mA 就是标准的 1-5 V，
// 手上只有万用表时靠这一行把电流读回来。
func loopVolts(mA, burden float64) float64 {
	if !aboveZero(burden) {
		return 0
	}
	return mA * 1e-3 * burden
}

// loopFault 把电流归到三档：-1 是像断线，1 是像超量程，0 是落在工作段里。
func loopFault(mA float64) int {
	switch {
	case mA < loopLive:
		return -1
	case mA > loopFull:
		return 1
	}
	return 0
}

// loopComplain 把四格草稿换成宿主那几句话之一，顺序按「谁先该被改」排：
// 读不出数的先改字，量程上下限相同的也改字，最后才轮到那两句关于回路的判断。
//
// 空草稿不算错：那只是还没打字。上下限那一条排在故障之前，是因为量程为 0 时百分比铺开来的
// 工程量根本没意义，这时候说「像断线」是在指错地方。
func loopComplain(low, high, current, burden string, o LoopToolOptions) string {
	if blank(low) || blank(high) || blank(current) {
		return ""
	}
	l, err := parseSigned(low)
	if err != nil {
		return o.Bad
	}
	h, err := parseSigned(high)
	if err != nil {
		return o.Bad
	}
	ma, err := parseSigned(current)
	if err != nil {
		return o.Bad
	}
	if !blank(burden) {
		if _, err := parseOhms(burden); err != nil {
			return o.Bad
		}
	}
	if h == l {
		return o.Same
	}
	switch loopFault(ma) {
	case -1:
		return o.Open
	case 1:
		return o.Full
	}
	return ""
}

// LoopToolOptions 是 4-20 mA 那一件的说法位。
type LoopToolOptions struct {
	// Low、High 是量程两端，Current 是读到的回路电流，Burden 是取样电阻（单位写在标题里，
	// 框里只放数；量程那两格不带单位，因为工程量的单位是这台变送器自己定的）。
	Low, High, Current, Burden string
	// Reading 是摊回工程量的那一行，Span 是量程百分比，Volts 是取样电阻两端的电压。
	Reading, Span, Volts string
	// Copy 是每行末尾那颗钮的字。四句各指一处：Bad 改框里的字，Same 改量程那两格，
	// Open 与 Full 说的是这一回路本身——断线还是超量程，去查表还是查线。
	Copy, Bad, Same, Open, Full string
	// Hint 是那句「0 mA 与 4 mA 不是一回事」的交代，整句由宿主给，留空就不画。
	Hint string
}

// LoopTool 把 4-20 mA 的回路电流摊成工程量，另报量程百分比与取样电阻上的电压。
//
// 四格都归宿主：那是手上这台变送器的参数，换一页也该还在。三行读数全是现算的，
// 不写回任何一格——把摊出来的工程量塞回量程下限是最蠢的一种自动纠正。
//
// 电压那一行只在取样电阻读得出正数时出现：那一格留空是「不接取样电阻」，不是「0 V」。
func LoopTool(label string, low, high, current, burden *float64, o LoopToolOptions) ui.Element {
	if label == "" || low == nil || high == nil || current == nil || burden == nil {
		panic(fmt.Sprintf("tmaitools: LoopTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Low, "Range low")
	word(&o.High, "Range high")
	word(&o.Current, "Loop (mA)")
	word(&o.Burden, "Shunt (Ω)")
	word(&o.Reading, "Engineering")
	word(&o.Span, "Span")
	word(&o.Volts, "Shunt (V)")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number")
	word(&o.Same, "range low and high are the same")
	word(&o.Open, "below 3.6 mA, the loop reads as open")
	word(&o.Full, "above 21 mA, the loop is past full scale")

	lowN := kit.MirrorPtr(low)
	highN := kit.MirrorPtr(high)
	maN := kit.MirrorPtr(current)
	shN := kit.MirrorPtr(burden)
	lowT := ui.NewSignal(numEcho(*low))
	highT := ui.NewSignal(numEcho(*high))
	maT := ui.NewSignal(numEcho(*current))
	shT := ui.NewSignal(numEcho(*burden))
	bad := ui.NewSignal("")

	note := func() {
		bad.Set(loopComplain(lowT.Peek(), highT.Peek(), maT.Peek(), shT.Peek(), o))
	}
	// typeIn 与 hostIn 与分压那两件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。read 是那一格的读法——量程与电流认负数，取样电阻不认。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func() {
		return func() {
			if got, err := read(draft.Peek()); err == nil {
				num.Set(got)
			}
			note()
		}
	}
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func(float64, float64) {
		return func(v, _ float64) {
			if got, err := read(draft.Peek()); err != nil || got != v {
				draft.Set(numEcho(v))
			}
			note()
		}
	}
	ui.Watch(lowN.Get, hostIn(lowT, lowN, parseSigned))
	ui.Watch(highN.Get, hostIn(highT, highN, parseSigned))
	ui.Watch(maN.Get, hostIn(maT, maN, parseSigned))
	ui.Watch(shN.Get, hostIn(shT, shN, parseOhms))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Low, func() { fieldText(lowT, o.Low).OnChange(typeIn(lowT, lowN, parseSigned)) })
			face(o.High, func() { fieldText(highT, o.High).OnChange(typeIn(highT, highN, parseSigned)) })
			face(o.Current, func() { fieldText(maT, o.Current).OnChange(typeIn(maT, maN, parseSigned)) })
			face(o.Burden, func() { fieldText(shT, o.Burden).OnChange(typeIn(shT, shN, parseOhms)) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 量程上下限相同就三行一起撤掉：摊出来的工程量与百分比都不存在，
			// 留一行「0」会让人以为这台表读到了零点。
			ui.Show(func() bool { _, err := loopValue(lowN.Get(), highN.Get(), maN.Get()); return err == nil }, func() {
				readout(o.Reading, func() string {
					v, _ := loopValue(lowN.Get(), highN.Get(), maN.Get())
					return trimUnit(v)
				}, o.Copy)
				readout(o.Span, func() string { return trimUnit(loopSpan(maN.Get())) + " %" }, o.Copy)
				ui.Show(func() bool { return aboveZero(shN.Get()) }, func() {
					readout(o.Volts, func() string {
						return siText(loopVolts(maN.Get(), shN.Get()), "V")
					}, o.Copy)
				})
			})
		})
	})
	return root
}
