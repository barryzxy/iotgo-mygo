package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是运放那两只电阻定的闭环增益：反相是 −Rf/Rin，同相是 1 + Rf/Rg。
//
// 它摆在一起而不是各做一件，因为这两条式子只差一个「1 +」，而那一截恰恰是新手最常漏的：
// 同相跟着 1，Rf = Rg 时是 2 倍而不是 1 倍。把模式做成一颗钮，那一个「1」就没地方可漏。
//
// 第四行「输入阻抗」是这一件最想让人看见的那一行：反相那一路它等于 Rin，同相那一路它
// 根本不在这两只电阻里——问的是芯片自己的共模输入阻抗。一句话答两问，比给人一个假数好。

// 模式那两个值归宿主存：0 是同相，1 是反相。与走线那件的内外层同一口径（那里 0 是外层）。
const (
	opaNonInv = 0
	opaInv    = 1
)

// opaGain 是那条增益式。两只电阻都要正的：0 Ω 的 Rg 是短路，读成「无穷大增益」等于把
// 一个填错了的格子包装成设计。认不出来时回 NaN 而不是 0——0 倍是一个真实的增益（跟随器
// 断开反馈），拿它当「没答案」会让人读出一句假话。
func opaGain(mode int, rg, rf float64) float64 {
	if !aboveZero(rg) || !aboveZero(rf) {
		return math.NaN()
	}
	if mode == opaInv {
		return -rf / rg
	}
	return 1 + rf/rg
}

// opaDb 把增益写成倍数之外的另一种问法：dB。取绝对值——反相那一路的负号说的是相位，
// 而增益带宽表上那一栏从来不带符号，混进去会让人以为少了 6 dB。
func opaDb(gain float64) float64 {
	if math.IsNaN(gain) || gain == 0 {
		return math.NaN()
	}
	return 20 * math.Log10(math.Abs(gain))
}

// opaWords 把那只接地的电阻按模式叫出名字：同相时它是 Rg（到地），反相时它是 Rin（
// 从信号源进来）。同一个格子、同一个数，两个名字——写死其一就会有一半人在填错的那一格。
func opaWords(mode int, o OpAmpToolOptions) string {
	if mode == opaInv {
		return o.Input
	}
	return o.Ground
}

// opaComplain 把三格草稿换成宿主那两句话之一：先问两只电阻读不读得出阻值，再问输入格
// 读不读得出一个数。两句话各指一处，各由不同的格修——把「读不出阻值」也报成「读不出数」，
// 人就不知道该去改哪一格。空格不算错：那只是一格还没打字。
func opaComplain(rg, rf, vin string, o OpAmpToolOptions) string {
	if blank(rg) || blank(rf) || blank(vin) {
		return ""
	}
	for _, text := range [2]string{rg, rf} {
		if _, err := parseOhms(text); err != nil {
			return o.BadOhm
		}
	}
	if _, err := parseSigned(vin); err != nil {
		return o.BadNum
	}
	return ""
}

// OpAmpToolOptions 是运放增益那一件的说法位。
type OpAmpToolOptions struct {
	// Mode 是那一排钮的标题，NonInverting 与 Inverting 是两颗钮的脸。
	Mode, NonInverting, Inverting string
	// Ground 与 Input 是同一格在两种模式下的名字（Rg 到地 / Rin 从源来），Feed 是那只
	// 反馈电阻，Signal 是要放大的那个电压（单位写在标题里）。
	Ground, Input, Feed, Signal string
	// Gain 是倍数，Db 是同一个数的另一种问法，Out 是输出，Zin 是输入阻抗那一行的标题，
	// ZinHigh 是同相那一档它不归这两只电阻管时写的那句话。
	Gain, Db, Out, Zin, ZinHigh string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：BadOhm 说那两只电阻，BadNum 说输入格。
	Copy, BadOhm, BadNum string
	// Hint 是那句「增益由电阻定，带宽与压摆由芯片定」的交代，整句由宿主给，留空就不画。
	Hint string
}

// OpAmpTool 按两只电阻与所选的接法算闭环增益，报出倍数、分贝、输出与输入阻抗。
//
// 模式、两只电阻与那个输入电压都归宿主：那是手上这张原理图的四个既成事实，换一页也该
// 还在。四行读数全是现算的，绝不回写任何一格——把算出的增益塞回反馈电阻那格，人下一轮
// 就再也看不出自己要的其实是 10 倍。
func OpAmpTool(label string, mode *int, rg, rf, vin *float64, o OpAmpToolOptions) ui.Element {
	if label == "" || mode == nil || rg == nil || rf == nil || vin == nil {
		panic(fmt.Sprintf("tmaitools: OpAmpTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Mode, "Configuration")
	word(&o.NonInverting, "Non-inverting")
	word(&o.Inverting, "Inverting")
	word(&o.Ground, "Rg to ground (Ω)")
	word(&o.Input, "Rin from source (Ω)")
	word(&o.Feed, "Rf feedback (Ω)")
	word(&o.Signal, "Input (V)")
	word(&o.Gain, "Gain")
	word(&o.Db, "Gain (dB)")
	word(&o.Out, "Output")
	word(&o.Zin, "Input impedance")
	word(&o.ZinHigh, "set by the op amp")
	word(&o.Copy, "Copy")
	word(&o.BadOhm, "not a resistance (4.7k, 4k7, 10R)")
	word(&o.BadNum, "not a number")

	// 认不得的模式退回同相那一档：与 indexOf 同一口径——钮上总会有一颗亮着，不能让面板
	// 顶着一排全灭的脸让人以为这格没填。
	*mode = opaClamp(*mode)
	mse := kit.MirrorPtr(mode)
	rgs := kit.MirrorPtr(rg)
	rfs := kit.MirrorPtr(rf)
	sig := kit.MirrorPtr(vin)
	// 三格草稿是本件自己的态：打到「10k」还差一只 k 时不该把上一轮的读数冲掉。
	// 电阻两格用 ohmText 起稿（与取档那件同一口径）：宿主存的是 10000，框里写「10 kΩ」
	// 才与图纸上那一行对得上，而 parseOhms 认得这串字回得去同一个数。
	rgT := ui.NewSignal(ohmText(*rg))
	rfT := ui.NewSignal(ohmText(*rf))
	vnT := ui.NewSignal(numEcho(*vin))
	bad := ui.NewSignal("")

	note := func() { bad.Set(opaComplain(rgT.Peek(), rfT.Peek(), vnT.Peek(), o)) }
	// typeIn 与 hostIn 与结温、晶振那几件同一条口径：认得出一个数才写宿主，认不出只报
	// 一句，把人刚敲到一半的那串字留着。电阻走认 k/M 的那一条，输入电压走认负数的那一条。
	// typeIn 不需要 echo——它只往宿主写数，不改框里那串字；hostIn 要，因为宿主那边可能
	// 存着「10000」而框里还写着上一轮的「9k1」，得把规范形态盖回去。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func() {
		return func() {
			if got, err := read(draft.Peek()); err == nil {
				num.Set(got)
			}
			note()
		}
	}
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error), echo func(float64) string) func(float64, float64) {
		return func(v, _ float64) {
			if got, err := read(draft.Peek()); err != nil || got != v {
				draft.Set(echo(v))
			}
			note()
		}
	}
	ui.Watch(rgs.Get, hostIn(rgT, rgs, parseOhms, ohmText))
	ui.Watch(rfs.Get, hostIn(rfT, rfs, parseOhms, ohmText))
	ui.Watch(sig.Get, hostIn(vnT, sig, parseSigned, numEcho))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Mode, func() {
				picker("tmaitools-opamp-mode", []string{o.NonInverting, o.Inverting},
					[]int{opaNonInv, opaInv}, mse, func(n int) { mse.Set(n) })
			})
			// 那一格的标题跟着模式换字（Rg ↔ Rin），所以整格重装一次：草稿件数与
			// 框里那串都存在信号里，重装不动它们，人看不见光标以外的损失。
			ui.DynamicOn(mse.Get, func(m int) {
				caption := opaWords(m, o)
				face(caption, func() {
					fieldText(rgT, caption).OnChange(typeIn(rgT, rgs, parseOhms))
				})
			})
			face(o.Feed, func() {
				fieldText(rfT, o.Feed).OnChange(typeIn(rfT, rfs, parseOhms))
			})
			face(o.Signal, func() {
				fieldText(vnT, o.Signal).OnChange(typeIn(vnT, sig, parseSigned))
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 读不出阻值就四行一起撤掉：留一行上一轮的倍数比不留更让人以为自己那格填对了。
			ui.Show(func() bool { return !math.IsNaN(opaGain(mse.Get(), rgs.Get(), rfs.Get())) }, func() {
				// 增益要算三遍（倍数、分贝、输出用的都是它），但它不是跨帧的态：包成闭包
				// 才每行都从信号现问（与结温、晶振那两件同一口径）。
				g := func() float64 { return opaGain(mse.Get(), rgs.Get(), rfs.Get()) }
				readout(o.Gain, func() string { return gainText(g()) }, o.Copy)
				readout(o.Db, func() string { return dbText(opaDb(g())) }, o.Copy)
				readout(o.Out, func() string { return outText(g() * sig.Get()) }, o.Copy)
				// 同相那一路的输入阻抗不归这两只电阻管，就把这句话写上去而不是给个数：
				// 报「10 kΩ」会让人觉得换大 Rg 就能提高输入阻抗——那正是反相那一路的事。
				readout(o.Zin, func() string {
					if mse.Get() == opaInv {
						return ohmText(rgs.Get())
					}
					return o.ZinHigh
				}, o.Copy)
			})
		})
	})
	return root
}

// opaClamp 把认不得的模式退回同相那一档（与上面那条交代配对，测试要钉的就是它）。
func opaClamp(mode int) int {
	if mode == opaInv {
		return opaInv
	}
	return opaNonInv
}

// gainText 把倍数写成「11 V/V」：单位写成 V/V 而不是留一个裸数，是为了让抄进笔记的那
// 一行仍然说的是电压比——「11」单独摆在那儿，第二天就没人记得它是倍数还是电阻比。
func gainText(g float64) string {
	if math.IsNaN(g) {
		return "—"
	}
	return twoText(g) + " V/V"
}

// dbText 把分贝写成「20.83 dB」。算不出来时留破折号：「-inf dB」是断开的反馈，
// 而这一件要报的「没答案」不该伪装成一个量出来的数。
func dbText(db float64) string {
	if math.IsNaN(db) || math.IsInf(db, 0) {
		return "—"
	}
	return twoText(db) + " dB"
}

// outText 把输出写成带前缀的伏：0 V 要印成「0 V」而不是破折号，那是一颗真的没信号的运放。
func outText(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	return siText(v, "V")
}
