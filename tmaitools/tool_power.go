package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是一颗电阻在自己身上烧掉多少瓦，以及那一档封装扛不扛得住。
//
// 限流那一件已经给了功耗，但它是从「我要多少毫安」倒推的；这里是反过来的问法——电压与
// 阻值都已经定死（分压、下拉、取样），人手上只有一个 datasheet 上的 1/8 W，要问的是这颗
// 会不会烫。所以这一件要的是封装而不是系列：买错的那一样是封装。

// pwrWords 是那五档片式封装的代号。它们是型号，两桌写的是同一串，所以不过译法钩子
// （与 pF/nF/µF、E6/E12/E24 同一条口径）。
var pwrWords = []string{"0402", "0603", "0805", "1206", "2512"}

// pwrRated 是与 pwrWords 同序的额定功率（瓦）。0805 那档是 1/8 W——板上最常见的一颗，
// 所以它也是认不得的档位退回去的那一个（与各件对越界值的宽容同一条口径）。
var pwrRated = []float64{1.0 / 16, 1.0 / 10, 1.0 / 8, 1.0 / 4, 1.0}

// pwrPkgs 是宿主存的那五个下标本身：picker 要的是一张 []int 档位表，而额定功率是浮点，
// 把 1/16 W 摊成整数会先被取整一次，那一档就不准了。
var pwrPkgs = []int{0, 1, 2, 3, 4}

// pwrPkgClamp 把宿主的档位收成那五档之一的下标。
func pwrPkgClamp(p int) int {
	if p < 0 || p >= len(pwrRated) {
		return 2
	}
	return p
}

// pwrRatedOf 读那一档封装扛得住的瓦数。
func pwrRatedOf(p int) float64 { return pwrRated[pwrPkgClamp(p)] }

// pwrWatts 是那颗电阻吃掉的功率：P = U²/R。两格都要正的——0 Ω 是一条导线，那时候
// U²/R 会炸出 +Inf 摆到面板上，而实情是那一格没填。
func pwrWatts(volt, ohms float64) float64 {
	if !aboveZero(volt) || !aboveZero(ohms) {
		return 0
	}
	return volt * volt / ohms
}

// pwrShare 是这一颗吃掉了额定的几成。百分比而不是「多了零点几瓦」是有意挑的形态：
// 换封装还是改电路，看的正是它离 100 % 有多远。
func pwrShare(watts, rated float64) float64 {
	if !aboveZero(rated) || watts < 0 {
		return 0
	}
	return watts / rated * 100
}

// pwrCeiling 是那一档封装在这个阻值上还能扛多大的电压：P = U²/R 反解成 U = √(PR)。
//
// 这一行是真会被抄走的数（选耐压、选限流），所以它跟着阻值走而不是跟着一句「0805 是
// 125 mW」走：同样 125 mW，10 kΩ 上是 35 V，100 Ω 上只有 3.5 V。
func pwrCeiling(rated, ohms float64) float64 {
	if !aboveZero(rated) || !aboveZero(ohms) {
		return 0
	}
	return math.Sqrt(rated * ohms)
}

// pwrComplain 把两格草稿换成宿主那三句话之一：先问读不读得出数，再问超没超额定。
//
// 电阻那一格另给一句：它认的是「4k7」而不是「4700」，说「不是一位于零的数」会把人
// 往小数点那边支走，而该改的其实是那个 k。空草稿不算错，那只是还没打字。
func pwrComplain(volt, ohms string, pkg int, o ResistorPowerToolOptions) string {
	if blank(volt) || blank(ohms) {
		return ""
	}
	v, err := parseNum(volt)
	if err != nil {
		return o.Bad
	}
	r, err := parseOhms(ohms)
	if err != nil {
		return o.NotOhm
	}
	if pwrShare(pwrWatts(v, r), pwrRatedOf(pkg)) > 100 {
		return o.Over
	}
	return ""
}

// ResistorPowerToolOptions 是额定功率那一件的说法位。
type ResistorPowerToolOptions struct {
	// Volt 与 Ohms 是两格输入的标题，Packages 是那一排封装钮的名字——钮上的 0402/0603
	// 是型号，不在说法位里。
	Volt, Ohms, Packages string
	// Dissipated 是吃掉的瓦数，Rated 是那一档扛得住的，Share 是占了额定几成，
	// Ceiling 是这个阻值上还能加到多少伏。
	Dissipated, Rated, Share, Ceiling string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」，NotOhm 是「这格读不出阻值」，
	// Over 是「已经超了额定」。
	Copy, Bad, NotOhm, Over string
	// Hint 是那句「额定点是自由空气 70 °C 上的」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ResistorPowerTool 按电压与阻值算耗散功率，并把它对着所选封装的额定点比一比。
//
// 四个数都归宿主：那是手上这张单子的既有设置，换一页也该还在。四行读数全是现算的，
// 不回写任何一格——把「最大电压」填回电压那一格，等于让人拿极限当工作点。
func ResistorPowerTool(label string, volts, ohms *float64, pkg *int, o ResistorPowerToolOptions) ui.Element {
	if label == "" || volts == nil || ohms == nil || pkg == nil {
		panic(fmt.Sprintf("tmaitools: ResistorPowerTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Volt, "Voltage (V)")
	word(&o.Ohms, "Resistance (Ω)")
	word(&o.Packages, "Package")
	word(&o.Dissipated, "Power dissipated")
	word(&o.Rated, "Rated power")
	word(&o.Share, "Share of rating")
	word(&o.Ceiling, "Max voltage")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.NotOhm, "not a resistance (4.7k, 4k7, 10R)")
	word(&o.Over, "above the rated power")

	*pkg = pwrPkgClamp(*pkg)
	vol := kit.MirrorPtr(volts)
	res := kit.MirrorPtr(ohms)
	sel := kit.MirrorPtr(pkg)
	// 两格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	volT := ui.NewSignal(numEcho(*volts))
	resT := ui.NewSignal(numEcho(*ohms))
	bad := ui.NewSignal("")

	note := func() { bad.Set(pwrComplain(volT.Peek(), resT.Peek(), sel.Peek(), o)) }
	// typeIn 与 hostIn 与限流、分压那几件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。read 是那一格的读法——电压只认纯数，电阻认「4k7」。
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
	ui.Watch(vol.Get, hostIn(volT, vol, parseNum))
	ui.Watch(res.Get, hostIn(resT, res, parseOhms))
	// 换封装不改那两格的数，只改扛不扛得住：四行读数里有三行挂在档位上。
	ui.Watch(sel.Get, func(v, _ int) { note() })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Volt, func() { fieldText(volT, o.Volt).OnChange(typeIn(volT, vol, parseNum)) })
			face(o.Ohms, func() { fieldText(resT, o.Ohms).OnChange(typeIn(resT, res, parseOhms)) })
			face(o.Packages, func() {
				picker("tmaitools-pwr-pkg", pwrWords, pwrPkgs, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留一行「0 W」比不留更让人以为这颗一点不热（与限流
			// 那件同一条口径）。档位在这里必须 Get——换封装要重算额定、占比与最大电压。
			ui.Show(func() bool { return aboveZero(vol.Get()) && aboveZero(res.Get()) }, func() {
				// 吃掉的瓦数要算两遍（那一行本身、还有占比用的比较），但它不是跨帧的态：
				// 存成变量会在装配那一轮冻住，包成闭包才每行都从信号现问。
				w := func() float64 { return pwrWatts(vol.Get(), res.Get()) }
				rated := func() float64 { return pwrRatedOf(sel.Get()) }
				readout(o.Dissipated, func() string { return siText(w(), "W") }, o.Copy)
				readout(o.Rated, func() string { return siText(rated(), "W") }, o.Copy)
				readout(o.Share, func() string { return twoText(pwrShare(w(), rated())) + " %" }, o.Copy)
				readout(o.Ceiling, func() string { return siText(pwrCeiling(rated(), res.Get()), "V") }, o.Copy)
			})
		})
	})
	return root
}
