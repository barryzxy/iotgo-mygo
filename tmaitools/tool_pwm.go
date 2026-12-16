package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是 PWM：占空比摊平成一个平均电压，频率再把那一拍摊成三段时长。
//
// 摆在一起算是有理由的——只有百分比时，30 % 听着像「小三分之一」，可它到底意味着多少伏、
// 多少毫秒的高电平，取决于那一路供电与那颗定时器的时钟。人真正要往别的算式里填的是后两个数。

// parseDuty 读那一格的占空比。与 parseNum 不同，它认 0：0 % 是「一直关着」，是一个合法的
// 读数而不是填错了格子，100 % 同理。负数与读不出的数照样拒——那才是真打错了。
func parseDuty(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	t = strings.ReplaceAll(t, ",", ".")
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || (v != 0 && !aboveZero(v)) {
		return 0, fmt.Errorf("tmaitools: %q is not a duty cycle", text)
	}
	return v, nil
}

// pwmVolts 是摊平后的平均电压：V × D。占空比越过 100 % 就不算了——那不是这一格的合法读数，
// 而 V×150 % 印在面板上看着和一个真数一模一样。
func pwmVolts(volt, duty float64) float64 {
	if !aboveZero(volt) || duty < 0 || duty > 100 {
		return 0
	}
	return volt * duty / 100
}

// pwmPeriod 是一拍的总长：1/f。频率读不出正数时回 0，调用方整块撤掉那三行而不是印「0 s」——
// 那说的是直流，与「没填时钟」恰好相反。
func pwmPeriod(freq float64) float64 {
	if !aboveZero(freq) {
		return 0
	}
	return 1 / freq
}

// pwmOn 与 pwmOff 是那一拍里高、低两段的时长。它们各自单列是有用的：驱动一个 MOS 管时
// 开通时间归栅极电荷管，续流时间归二极管管，两头吃的东西不是一个。
func pwmOn(freq, duty float64) float64 {
	return pwmPeriod(freq) * duty / 100
}

func pwmOff(freq, duty float64) float64 {
	p := pwmPeriod(freq)
	if p <= 0 {
		return 0
	}
	return p - pwmOn(freq, duty)
}

// pwmComplain 把三格草稿换成宿主那两句话之一：先问读不读得出数，再问占空比超没超 100。
//
// 顺序是有讲究的——「10,」那串才打完一半时那一格可能读成 0，这时候说「超过 100 %」是把人
// 往数字那边支走，而该说的只有「这格读不出一个数」。空草稿不算错：那只是一格还没打字。
func pwmComplain(volt, duty, freq string, o PwmToolOptions) string {
	for _, text := range [3]string{volt, duty, freq} {
		if blank(text) {
			return ""
		}
	}
	d, err := parseDuty(duty)
	if err != nil {
		return o.Bad
	}
	if _, err := parseNum(volt); err != nil {
		return o.Bad
	}
	if _, err := parseNum(freq); err != nil {
		return o.Bad
	}
	// 到这里三格都读得出了，只剩那一种要改数的情形：占空比写过了头。
	if d > 100 {
		return o.Over
	}
	return ""
}

// pwmShown 说平均电压那一行该不该摆：供电要读得出正数，占空比要落在 0–100（含两头）。
//
// 0 % 是有意摆着的——「0 V」在那一刻是正确答案，与「这格没填」不同，而后者已经被上面
// 那句空草稿的判断挡在报错之外了。
func pwmShown(volt, duty float64) bool {
	return aboveZero(volt) && duty >= 0 && duty <= 100
}

// PwmToolOptions 是占空比那一件的说法位。
type PwmToolOptions struct {
	// Volt、Duty 与 Freq 是三格输入的标题，单位写在标题里，框里只放数字。
	Volt, Duty, Freq string
	// Avg 是摊平后的电压，Period/On/Off 是一拍的三段时长。
	Avg, Period, On, Off string
	// Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个数」，Over 是「占空比过了 100」。
	Copy, Bad, Over string
	// Hint 是那句「平均电压只在负载自己滤波时才成立」的交代，整句由宿主给，留空就不画。
	Hint string
}

// PwmTool 按供电、占空比与频率算平均电压，以及那一拍的高、低电平各有多长。
//
// 三个数都归宿主：那是手上这路 PWM 的那一对设置，换一页也该还在。四行读数全是现算的，
// 不回写任何一格——占空比是输入，平均电压是它的推论，把推论塞回输入会把人下一步的换算带歪。
func PwmTool(label string, volt, duty, freq *float64, o PwmToolOptions) ui.Element {
	if label == "" || volt == nil || duty == nil || freq == nil {
		panic(fmt.Sprintf("tmaitools: PwmTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Volt, "Voltage (V)")
	word(&o.Duty, "Duty (%)")
	word(&o.Freq, "Frequency (Hz)")
	word(&o.Avg, "Average (V)")
	word(&o.Period, "Period")
	word(&o.On, "On time")
	word(&o.Off, "Off time")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Over, "duty is above 100 %")

	vol := kit.MirrorPtr(volt)
	dut := kit.MirrorPtr(duty)
	frq := kit.MirrorPtr(freq)
	// 三格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	volT := ui.NewSignal(numEcho(*volt))
	dutT := ui.NewSignal(numEcho(*duty))
	frqT := ui.NewSignal(numEcho(*freq))
	bad := ui.NewSignal("")

	note := func() { bad.Set(pwmComplain(volT.Peek(), dutT.Peek(), frqT.Peek(), o)) }
	// typeIn 与 hostIn 与限流、RC 那两件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。read 是那一格的读法——供电与频率要正的，占空比认 0。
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
	ui.Watch(dut.Get, hostIn(dutT, dut, parseDuty))
	ui.Watch(frq.Get, hostIn(frqT, frq, parseNum))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Volt, func() { fieldText(volT, o.Volt).OnChange(typeIn(volT, vol, parseNum)) })
			face(o.Duty, func() { fieldText(dutT, o.Duty).OnChange(typeIn(dutT, dut, parseDuty)) })
			face(o.Freq, func() { fieldText(frqT, o.Freq).OnChange(typeIn(frqT, frq, parseNum)) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 摊不出平均电压就整块撤掉：一行「0 V」说的是 0 % 占空比，与「这格还没填」
			// 恰好相反，而后者才是当时的实情。
			ui.Show(func() bool { return pwmShown(vol.Get(), dut.Get()) }, func() {
				readout(o.Avg, func() string { return siText(pwmVolts(vol.Get(), dut.Get()), "V") }, o.Copy)
				// 没填频率时只留平均电压那一行：那三行时长是频率的推论，硬算会印出「+Inf s」。
				ui.Show(func() bool { return pwmPeriod(frq.Get()) > 0 }, func() {
					readout(o.Period, func() string { return siText(pwmPeriod(frq.Get()), "s") }, o.Copy)
					readout(o.On, func() string { return siText(pwmOn(frq.Get(), dut.Get()), "s") }, o.Copy)
					readout(o.Off, func() string { return siText(pwmOff(frq.Get(), dut.Get()), "s") }, o.Copy)
				})
			})
		})
	})
	return root
}
