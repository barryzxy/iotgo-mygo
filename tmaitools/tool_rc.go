package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是一级 RC：分压下来那路进 ADC 之前常挂的那一颗电容，配上它前面的电阻。
//
// 电容分成「一个数 + 一档单位」而不是让人写「100n」：皮法到微法差六个数量级，写成一串
// 数字会数零数错，而 pF/nF/µF 三颗钮正是 datasheet 上那三档。电阻那一格照旧认「10k」——
// 那是这一件最常填的写法。

// rcUnits 是那三档电容对应的十的幂（下标即宿主的档位值）。
var rcUnits = []int{-12, -9, -6}

// rcUnitWords 是那三档的字。它们是单位符号，两桌写的是同一串，所以不过译法钩子（同 E6、CRC）。
var rcUnitWords = []string{"pF", "nF", "µF"}

// rcUnitClamp 把宿主的档位收成那三档之一，越界退 nF——那是这一件开局该摆的那一档。
func rcUnitClamp(u int) int {
	for _, got := range rcUnits {
		if got == u {
			return u
		}
	}
	return -9
}

// rcFarad 把「数值 + 档位」摊成法特。档位存的就是十的幂本身（-12、-9、-6），所以这里不必
// 再查一遍表——宿主持有一个能直接读的数，比持有一个下标更不容易错位。
func rcFarad(v float64, unit int) float64 {
	return v * math.Pow(10, float64(rcUnitClamp(unit)))
}

// rcTau 是时间常数 τ = RC：一步输入过去，负载上那一份电压走完了它的 63 %。
//
// 两个数都要正的：0 Ω 与 0 F 各意味着「没有电阻」与「没有电容」，那都不是一级滤波，
// 而 1/2πRC 会在那时候炸出一个 +Inf 摆到面板上。
func rcTau(ohms, farads float64) float64 {
	if !aboveZero(ohms) || !aboveZero(farads) {
		return 0
	}
	return ohms * farads
}

// rcCut 是 -3 dB 那个拐角：信号到这一频率只剩 0.707。
func rcCut(ohms, farads float64) float64 {
	tau := rcTau(ohms, farads)
	if tau <= 0 {
		return 0
	}
	return 1 / (2 * math.Pi * tau)
}

// rcSettle 是「走到离终值 1 % 以内」要多久：一阶系统按指数逼近，1 % 就是 ln(100) 个 τ。
//
// 单列这一行是必要的——人真正关心的是「采样之前要等多久」，而课本上说的是 τ。
// 写 5τ 也行，但 5τ 落到的其实是 0.67 %，与「1 % 以内」不是一件事，这里按式子来。
func rcSettle(ohms, farads float64) float64 {
	return rcTau(ohms, farads) * math.Log(100)
}

// rcComplain 把两格草稿换成那一句：任一格空着都不报（那只是还没打字），读不出正数才报。
func rcComplain(ohms, farads string, o RCToolOptions) string {
	if blank(ohms) || blank(farads) {
		return ""
	}
	_, err := parseOhms(ohms)
	if err != nil {
		return o.Bad
	}
	_, err = parseNum(farads)
	if err != nil {
		return o.Bad
	}
	return ""
}

// RCToolOptions 是一级 RC 那一件的说法位。
type RCToolOptions struct {
	// Resistor 与 Capacitor 是两格输入的标题，Unit 是那一排档位钮的名字。三档字面是 pF/nF/µF，
	// 属单位符号，不在说法位里。
	Resistor, Capacitor, Unit string
	// Tau 是时间常数，Cut 是 -3 dB 拐角，Settle 是「走进 1 % 以内」那一段时间。
	Tau, Cut, Settle string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个正数」。
	Copy, Bad string
	// Hint 是那句「电容翻倍、拐角降十倍」的交代，整句由宿主给，留空就不画。
	Hint string
}

// RCTool 按电阻与电容算一阶 RC 的时间常数、-3 dB 拐角与稳定所需的时间。
//
// 三格都归宿主：那是手上这块板的那一对数，换一页也该还在。三行读数全是现算的，
// 不写回任何一格。
func RCTool(label string, ohms, cap *float64, unit *int, o RCToolOptions) ui.Element {
	if label == "" || ohms == nil || cap == nil || unit == nil {
		panic(fmt.Sprintf("tmaitools: RCTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Resistor, "Resistance (Ω)")
	word(&o.Capacitor, "Capacitance")
	word(&o.Unit, "Unit")
	word(&o.Tau, "Time constant")
	word(&o.Cut, "Cut-off")
	word(&o.Settle, "Within 1 %")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")

	*unit = rcUnitClamp(*unit)
	res := kit.MirrorPtr(ohms)
	capN := kit.MirrorPtr(cap)
	sel := kit.MirrorPtr(unit)
	// 草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	resT := ui.NewSignal(numEcho(*ohms))
	capT := ui.NewSignal(numEcho(*cap))
	bad := ui.NewSignal("")

	note := func() { bad.Set(rcComplain(resT.Peek(), capT.Peek(), o)) }
	// typeIn 与 hostIn 与限流、分压那两件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。read 是那一格的读法——电阻认「10k」，电容只认纯数。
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
	ui.Watch(res.Get, hostIn(resT, res, parseOhms))
	ui.Watch(capN.Get, hostIn(capT, capN, parseNum))
	// 换单位不改电容那一格的数，只改它摊成的法特数：三行读数都挂在 sel 上。
	ui.Watch(sel.Get, func(v, _ int) { note() })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Resistor, func() { fieldText(resT, o.Resistor).OnChange(typeIn(resT, res, parseOhms)) })
			face(o.Capacitor, func() { fieldText(capT, o.Capacitor).OnChange(typeIn(capT, capN, parseNum)) })
			face(o.Unit, func() {
				picker("tmaitools-rc-unit", rcUnitWords, rcUnits, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就三行一起撤掉：一行「0 s」比不留更让人以为没接电容。
			// 档位在这里必须 Get——换 pF/nF/µF 三行都要重算。
			ui.Show(func() bool { return rcTau(res.Get(), rcFarad(capN.Get(), sel.Get())) > 0 }, func() {
				// 摊成法特的那个数要用三遍，但它不是跨帧的态：包成闭包才每行现问
				// （与限流那件同一条理由）。
				far := func() float64 { return rcFarad(capN.Get(), sel.Get()) }
				readout(o.Tau, func() string { return siText(rcTau(res.Get(), far()), "s") }, o.Copy)
				readout(o.Cut, func() string { return siText(rcCut(res.Get(), far()), "Hz") }, o.Copy)
				readout(o.Settle, func() string { return siText(rcSettle(res.Get(), far()), "s") }, o.Copy)
			})
		})
	})
	return root
}
