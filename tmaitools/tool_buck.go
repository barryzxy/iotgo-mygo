package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是降压（BUCK）那颗电感的粗选值：给定进出电压、负载电流、开关频率与允许的
// 电感纹波电流，反解出 L。
//
// 式子本身只有一行，值得单开一面的原因是它有三个前提，而漏掉任一个都会让人把「算出的
// 那个值」当成能用的那颗：一是它只在连续导通（CCM）下成立，轻载时纹波电流超过负载电流
// 就进断续模式，式子算出的 L 不再解释得通；二是它没算二极管或同步管的压降，占空比因此
// 是理想值；三是 datasheet 上那颗电感的饱和电流要高于算出的峰值，而不是额定值。
// 所以这里连着报出占空比、纹波电流与峰值电流——最后那一个才是挑磁芯时要拿去比的那个数。
//
// 与原型不同，这一件没有那颗「计算」钮：本库工具箱的每一格都是现算的，改一个数读数跟着
// 变，不必让人每次都要按一次才知道自己填错了。

// buckRipples 是那三挡允许的纹波比例，取 20/30/40 %——工程上最常按的就是这一带。
// 三挡写成一排钮而不是给一格让人填百分数，是因为这一格的数只在 0 到 100 之间才有意义，
// 填成「300」的式子照样能算出一个 L，看着正经，其实是把电感选小了十倍。
// 它们是数，两桌写的是同一串，所以不过译法钩子（与走线、过孔那两件的温升挡同一口径）。
var buckRipples = []string{"20", "30", "40"}

// bkRippleClamp 把认不得的百分比退回 30 %：与 ledSeriesClamp 同一口径——一排钮里
// 总会有一颗亮着，不能让面板顶着一排全灭的脸让人以为这一格还没填。
func bkRippleClamp(pct int) int {
	for _, n := range []int{20, 30, 40} {
		if pct == n {
			return n
		}
	}
	return 30
}

// bkDuty 是理想占空比 D = Vout/Vin。读不出输入电压时回 NaN，不回 0：0% 是一个能说的
// 数（没开开关），拿它当「没答案」会让人读出一句假话。
func bkDuty(vin, vout float64) float64 {
	if !aboveZero(vin) || !aboveZero(vout) {
		return math.NaN()
	}
	return vout / vin
}

// bkRipple 是允许的电感纹波电流 ΔIL = (ripple%/100) × Iout。它由负载电流的一个比例
// 定，而不是由人直接填安培数——「纹波取 30%」是手上那颗芯片 datasheet 上写着的选法，
// 换成安培数就得先心算一次，而心算那一次最容易错。
func bkRipple(iout float64, pct int) float64 {
	if !aboveZero(iout) || pct <= 0 {
		return math.NaN()
	}
	return iout * float64(pct) / 100
}

// bkHenry 是那条主式：L = Vout(Vin − Vout) / (f · ΔIL · Vin)，返回亨利。
//
// 频率按 kHz 收（那是 datasheet 上写数的单位），所以在这里乘 1000，不在调用处乘——
// 漏乘这一千会算出一颗大一千倍的电感，而它看着完全像个正常值。
//
// Vin 必须高过 Vout：降压不是升压，相等时分子为零、更小则为负数。这里回 NaN 而不是
// 让人抄一个负的电感值，报错的那一句由 bkComplain 单独给出，好指到该改的那一格。
func bkHenry(vin, vout, iout, khz float64, pct int) float64 {
	dil := bkRipple(iout, pct)
	d := bkDuty(vin, vout)
	if math.IsNaN(dil) || math.IsNaN(d) || !aboveZero(khz) || vin <= vout {
		return math.NaN()
	}
	return vout * (vin - vout) / (khz * 1000 * dil * vin)
}

// bkPeak 是电感电流的峰值 Iout + ΔIL/2。挑电感时要拿去和饱和电流比的是这个数，
// 不是负载电流本身——只看 Iout 会挑到一颗在纹波顶上刚好饱和的磁芯。
func bkPeak(iout, dil float64) float64 {
	if !aboveZero(iout) || math.IsNaN(dil) {
		return math.NaN()
	}
	return iout + dil/2
}

// bkComplain 把四格草稿换成宿主那两句话之一：先问四格里有没有哪格读不出一个正数，
// 再问输入电压高没高过输出。顺序不能反——「1,2」那串才打一半时可能读成 0，这时候说
// 「输入没高过输出」是把人往错的格子上支走。空格不算错：那只是一格还没打字。
func bkComplain(vin, vout, iout, khz string, o BuckToolOptions) string {
	texts := [4]string{vin, vout, iout, khz}
	vals := [4]float64{}
	for i, text := range texts {
		if blank(text) {
			return ""
		}
		v, err := parseNum(text)
		if err != nil {
			return o.Bad
		}
		vals[i] = v
	}
	if vals[0] <= vals[1] {
		return o.Under
	}
	return ""
}

// BuckToolOptions 是降压电感那一件的说法位。
type BuckToolOptions struct {
	// 四格输入的标题，单位写在标题里，框里只放数字。
	Vin, Vout, Iout, Freq, Ripple string
	// Duty 是理想占空比，Inductance 是要选的那颗电感，RippleCurrent 是 ΔIL，
	// PeakCurrent 是挑磁芯时要拿去比饱和电流的那个数。四行都是现算的读数。
	Duty, Inductance, RippleCurrent, PeakCurrent string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，
	// Under 是「读得出来，但输入没高过输出」——后者改的是那两格谁大。
	Copy, Bad, Under string
	// Hint 是那句「只在连续导通下成立、比的是饱和电流」的交代，整句由宿主给，留空就不画。
	Hint string
}

// BuckTool 按进出电压、负载电流与开关频率算降压那颗电感，并连着报出占空比、纹波电流
// 与峰值电流。
//
// 五个数都归宿主：那是一块板的既成事实，换一页也该还在。四行读数全是现算的，绝不回写
// 任何一格——把算出的电感塞回频率那格，人下一轮就再也看不出自己要的其实是 500 kHz。
func BuckTool(label string, vin, vout, iout, freq *float64, ripple *int, o BuckToolOptions) ui.Element {
	if label == "" || vin == nil || vout == nil || iout == nil || freq == nil || ripple == nil {
		panic(fmt.Sprintf("tmaitools: BuckTool %q needs a label and five bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Vin, "Input voltage (V)")
	word(&o.Vout, "Output voltage (V)")
	word(&o.Iout, "Load current (A)")
	word(&o.Freq, "Switching frequency (kHz)")
	word(&o.Ripple, "Current ripple (%)")
	word(&o.Duty, "Duty cycle")
	word(&o.Inductance, "Inductance")
	word(&o.RippleCurrent, "Ripple current")
	word(&o.PeakCurrent, "Peak current")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Under, "input is not above the output")

	// 纹波挡位夹在镜像之前：先建信号再改宿主那份，两边就会带着一个没人画的差值开机。
	*ripple = bkRippleClamp(*ripple)
	vins := kit.MirrorPtr(vin)
	vouts := kit.MirrorPtr(vout)
	iouts := kit.MirrorPtr(iout)
	freqs := kit.MirrorPtr(freq)
	rips := kit.MirrorPtr(ripple)
	// 四格草稿是本件自己的态：打到「1,」还差后半截时不该把上一轮的读数冲掉。
	// 全按宿主那四个数现起的稿，因为存的是数而不是文本，得有一个规范形态可回。
	viT := ui.NewSignal(numEcho(*vin))
	voT := ui.NewSignal(numEcho(*vout))
	ioT := ui.NewSignal(numEcho(*iout))
	frT := ui.NewSignal(numEcho(*freq))
	bad := ui.NewSignal("")

	note := func() { bad.Set(bkComplain(viT.Peek(), voT.Peek(), ioT.Peek(), frT.Peek(), o)) }
	// typeIn 与 hostIn 与结温、晶振那几件同一条口径：认得出一个数才写宿主，认不出只报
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
	ui.Watch(vins.Get, hostIn(viT, vins))
	ui.Watch(vouts.Get, hostIn(voT, vouts))
	ui.Watch(iouts.Get, hostIn(ioT, iouts))
	ui.Watch(freqs.Get, hostIn(frT, freqs))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Vin, func() { fieldText(viT, o.Vin).OnChange(typeIn(viT, vins)) })
			face(o.Vout, func() { fieldText(voT, o.Vout).OnChange(typeIn(voT, vouts)) })
			face(o.Iout, func() { fieldText(ioT, o.Iout).OnChange(typeIn(ioT, iouts)) })
			face(o.Freq, func() { fieldText(frT, o.Freq).OnChange(typeIn(frT, freqs)) })
			face(o.Ripple, func() {
				picker("tmaitools-buck-ripple", buckRipples, []int{20, 30, 40}, rips,
					func(n int) { rips.Set(bkRippleClamp(n)) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留一行上一轮的微亨数比不留更让人以为自己那格填对了
			// ——「12」敲成「21」时输入低于输出，只问宿主就看不出框里已经变了。
			ui.Show(func() bool {
				return !math.IsNaN(bkHenry(vins.Get(), vouts.Get(), iouts.Get(), freqs.Get(), rips.Get()))
			}, func() {
				// 式子要算几遍（电感、纹波、峰值各问一次），但它们不是跨帧的态：包成闭包
				// 才每行都从信号现问（与结温、晶振那两件同一口径）。
				l := func() float64 {
					return bkHenry(vins.Get(), vouts.Get(), iouts.Get(), freqs.Get(), rips.Get())
				}
				dil := func() float64 { return bkRipple(iouts.Get(), rips.Get()) }
				// 占空比写成百分数而不是 0.4167：这一行的用处是拿去和芯片 datasheet 上
				// 那个「最大占空比」比，而那一栏从来写作百分数（与额定功率那件同一写法）。
				readout(o.Duty, func() string {
					return twoText(bkDuty(vins.Get(), vouts.Get())*100) + " %"
				}, o.Copy)
				readout(o.Inductance, func() string { return siText(l(), "H") }, o.Copy)
				readout(o.RippleCurrent, func() string { return siText(dil(), "A") }, o.Copy)
				readout(o.PeakCurrent, func() string { return siText(bkPeak(iouts.Get(), dil()), "A") }, o.Copy)
			})
		})
	})
	return root
}
