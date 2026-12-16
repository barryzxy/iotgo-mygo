package tmaitools

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是两颗电阻搭出来的分压：把 12 V、24 V 那一路读进 3.3 V 的 ADC 之前，
// 板上最常见的那一级就是它。
//
// 四格里三格必填、一格可空：满量程留空就是「只要分压比，不换算成码」——一片 0-10 V 的
// 变送器接的是电压表而不是 ADC，那时候硬塞一个 3.3 只会凭空多出一行读不出的数。
// 两格电阻走 parseOhms（人会写「10k」），两格电压走 parseNum（电压没有 k 量级，
// 把 10k 读成 10 会算出一个看着完全正经的分压比）。

// divBits 是片上 ADC 常配的那几档分辨率。
//
// 只给这四档：8/10/12/16 覆盖了从老式 8 位到 STM32、ESP32 那类 12 位与带过采样的 16 位，
// 而 9 位、11 位那些机器基本不存在——把档位做成自由输入框，就会有人填 10 却想问 1024 还是 1023。
var divBits = []int{8, 10, 12, 16}

// divBitsClamp 把宿主的档位收成那四档之一，零值与越界退 12——那是这一件开局该摆的那一档，
// 也是现在绝大多数片上 ADC 的分辨率（与限流那件退 E24 同一条口径）。
func divBitsClamp(n int) int {
	for _, got := range divBits {
		if got == n {
			return n
		}
	}
	return 12
}

// divVolts 是分压那一条式子：下臂分到的是总阻里它自己那一份。
//
// 三格都要正的数：R1 为 0 等于把输入直接接到 ADC（那一片可能当场就烧），R2 为 0 分出来
// 永远是零，输入为 0 则整件事没有意义。报错而不是给个 0——这一件的正文是那个电压，
// 一个错的 0 会被抄进代码里。
func divVolts(vin, top, bottom float64) (float64, error) {
	switch {
	case !aboveZero(vin), !aboveZero(top), !aboveZero(bottom):
		return 0, fmt.Errorf("tmaitools: input and both arms must each be above zero")
	}
	return vin * bottom / (top + bottom), nil
}

// divRead 按各自的读法收那三格必填的草稿：两格电压认纯数字，两格电阻认「10k」。
func divRead(vin, top, bottom string) (float64, float64, float64, error) {
	v, err := parseNum(vin)
	if err != nil {
		return 0, 0, 0, err
	}
	r1, err := parseOhms(top)
	if err != nil {
		return 0, 0, 0, err
	}
	r2, err := parseOhms(bottom)
	if err != nil {
		return 0, 0, 0, err
	}
	return v, r1, r2, nil
}

// divRatioText 写成「1:N」——那是人会说的话（「十倍衰减」）。N 是上臂比下臂大多少倍，
// 所以下臂更大时它小于 1，也照写不将对调：把 1:0.2 悄悄写成 5:1 就看不出这是升压侧了。
func divRatioText(top, bottom float64) string {
	if !aboveZero(bottom) {
		return "0"
	}
	return "1:" + trimUnit(top/bottom)
}

// divBleeder 是这一串自己流掉的电流：分压电阻不是白挂的，它时刻在从输入端抽这一份。
//
// 单独报它是必要的——电池供电的场合，一对 10 kΩ 与 10 kΩ 挂在 12 V 上是 600 µA 一直在漏，
// 而把它换到 1 MΩ 只流 6 µA，代价是下一段要说的那件事。
func divBleeder(vin, top, bottom float64) float64 {
	if !aboveZero(top) || !aboveZero(bottom) {
		return 0
	}
	return vin / (top + bottom)
}

// divCode 把分下来的电压换算成 ADC 的数字读数：满量程对 2 的位幂减一，四舍五入到最近那一级。
//
// 越界不裁到顶格：一个 6 V 的输入在 3.3 V 满量程下会报出 7443，那正是让人停下来的样子——
// 本件另有那句「超过满量程」在说明为什么，读数只负责把式子算对。裁成 4095 反而把「填错了」
// 与「真撞顶」混成同一个数。
func divCode(vout, scale float64, bits int) int {
	if !aboveZero(scale) {
		return 0
	}
	full := math.Pow(2, float64(divBitsClamp(bits))) - 1
	return int(math.Round(vout / scale * full))
}

// blank 认那一格是不是还没打字。
func blank(text string) bool { return strings.TrimSpace(text) == "" }

// divComplain 把四格草稿换成宿主那两句话之一：先问读不读得出数，再问分下来的电压高过
// 满量程没有。
//
// 顺序是有讲究的——满量程那格正打到一半时，输入可能读不出数，这时候说「超过量程」是把人
// 往电阻那边支走，而该说的只有「这格读不出一个数」。空草稿不算错：三格必填的那三格里
// 任一格空着都只是还没打字，而满量程那一格本来就允许空着（空着就是不换算）。
func divComplain(vin, top, bottom, scale string, o DividerToolOptions) string {
	if blank(vin) || blank(top) || blank(bottom) {
		return ""
	}
	v, r1, r2, err := divRead(vin, top, bottom)
	if err != nil {
		return o.Bad
	}
	if blank(scale) {
		return ""
	}
	fs, err := parseNum(scale)
	if err != nil {
		return o.Bad
	}
	if got, _ := divVolts(v, r1, r2); got > fs {
		return o.Over
	}
	return ""
}

// DividerToolOptions 是分压器那一件的说法位。
type DividerToolOptions struct {
	// Vin、Top、Bottom 是三格必填输入的标题（单位写在标题里，框里只放数），Scale 是那格
	// 可空的满量程。Resolution 是位数那一排的名字；四颗钮的脸是纯数字，两桌写的是同一串，
	// 所以不占说法位（与 E6/E12/E24 那种带字母的标准号不同）。
	Vin, Top, Bottom, Scale, Resolution string
	// Out 是分下来的电压，Ratio 是它比输入少多少倍，Bleeder 是这一串自己漏掉的电流，
	// Code 是那个电压在所选满量程与位宽下读成几。四行都是现算的读数。
	Out, Ratio, Bleeder, Code string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个数」，
	// Over 是「读得出来，但分压高过满量程」——前者改框里的字，后者换电阻。
	Copy, Bad, Over string
	// Hint 是那句「分压器硬则费电、软则被采样拖塌」的交代，整句由宿主给，留空就不画。
	Hint string
}

// DividerTool 按输入与上下臂算分压输出，并在给了满量程时把它换算成 ADC 码。
//
// 四格输入与位宽都归宿主：那是手上这块板的参数，换一页也该还在。四行读数全是现算的，
// 不写回任何一格——把「3.1 V」塞回输入那一格是最蠢的一种自动纠正。
//
// ADC 码那一行只在满量程读得出正数时出现：满量程留空是「不算码」，不是「算成 0」。
func DividerTool(label string, vin, top, bottom, scale *float64, bits *int, o DividerToolOptions) ui.Element {
	if label == "" || vin == nil || top == nil || bottom == nil || scale == nil || bits == nil {
		panic(fmt.Sprintf("tmaitools: DividerTool %q needs a label and five bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Vin, "Input (V)")
	word(&o.Top, "Top R1 (Ω)")
	word(&o.Bottom, "Bottom R2 (Ω)")
	word(&o.Scale, "Full scale (V)")
	word(&o.Resolution, "Resolution")
	word(&o.Out, "Output")
	word(&o.Ratio, "Ratio")
	word(&o.Bleeder, "Bleeder")
	word(&o.Code, "ADC code")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number or resistance")
	word(&o.Over, "output is above the ADC full scale")

	*bits = divBitsClamp(*bits)
	vinN := kit.MirrorPtr(vin)
	r1N := kit.MirrorPtr(top)
	r2N := kit.MirrorPtr(bottom)
	fsN := kit.MirrorPtr(scale)
	sel := kit.MirrorPtr(bits)
	// 四格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	vinT := ui.NewSignal(numEcho(*vin))
	r1T := ui.NewSignal(numEcho(*top))
	r2T := ui.NewSignal(numEcho(*bottom))
	fsT := ui.NewSignal(numEcho(*scale))
	bad := ui.NewSignal("")

	// note 是那一行红字唯一的算口：四格草稿都从 Peek 读，因为它只在字变动时问一次，
	// 不需要为它重画别的什么。
	note := func() { bad.Set(divComplain(vinT.Peek(), r1T.Peek(), r2T.Peek(), fsT.Peek(), o)) }
	// typeIn 是那一格唯一的写回口：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着——清掉它等于不许人继续打。read 是那一格的读法。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func() {
		return func() {
			if got, err := read(draft.Peek()); err == nil {
				num.Set(got)
			}
			note()
		}
	}
	// 宿主在别处改了数才重写那一格：框里那串字若已经指的不是这个数，说明它是从别处来的；
	// 若本来就是同一个数，就不许动它——「10k」被改写成「10000」是白丢一次打字。
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64], read func(string) (float64, error)) func(float64, float64) {
		return func(v, _ float64) {
			if got, err := read(draft.Peek()); err != nil || got != v {
				draft.Set(numEcho(v))
			}
			note()
		}
	}
	ui.Watch(vinN.Get, hostIn(vinT, vinN, parseNum))
	ui.Watch(r1N.Get, hostIn(r1T, r1N, parseOhms))
	ui.Watch(r2N.Get, hostIn(r2T, r2N, parseOhms))
	ui.Watch(fsN.Get, hostIn(fsT, fsN, parseNum))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Vin, func() { fieldText(vinT, o.Vin).OnChange(typeIn(vinT, vinN, parseNum)) })
			face(o.Top, func() { fieldText(r1T, o.Top).OnChange(typeIn(r1T, r1N, parseOhms)) })
			face(o.Bottom, func() { fieldText(r2T, o.Bottom).OnChange(typeIn(r2T, r2N, parseOhms)) })
			face(o.Scale, func() { fieldText(fsT, o.Scale).OnChange(typeIn(fsT, fsN, parseNum)) })
			// 位宽那一排的字是纯数字，直接从档位拼：为「12」立一个说法位只会多一条
			// 谁都译不动的词条。
			face(o.Resolution, func() {
				picker("tmaitools-div-bits", []string{"8", "10", "12", "16"}, divBits, sel,
					func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留四行空值比不留更让人以为工具坏了（与限流那件
			// 同一条口径）。位宽在这里必须 Get——换档要重算 ADC 码那一行。
			ui.Show(func() bool { _, err := divVolts(vinN.Get(), r1N.Get(), r2N.Get()); return err == nil }, func() {
				// 分下来的电压要算三遍（输出、码、还有那句超限用的比较），但它不是跨帧的态：
				// 存成变量会在装配那一轮冻住，包成闭包才每行都从信号现问。
				out := func() float64 { v, _ := divVolts(vinN.Get(), r1N.Get(), r2N.Get()); return v }
				readout(o.Out, func() string { return siText(out(), "V") }, o.Copy)
				readout(o.Ratio, func() string { return divRatioText(r1N.Get(), r2N.Get()) }, o.Copy)
				readout(o.Bleeder, func() string {
					return siText(divBleeder(vinN.Get(), r1N.Get(), r2N.Get()), "A")
				}, o.Copy)
				// 满量程读不出正数时这一行整条撤掉，而不是报一个 0：0 是「测到零点」，
				// 与「没填满量程」是两件事，混在一起会让人以为 ADC 读丢了数。
				ui.Show(func() bool { return aboveZero(fsN.Get()) }, func() {
					readout(o.Code, func() string {
						return fmt.Sprintf("%d", divCode(out(), fsN.Get(), sel.Get()))
					}, o.Copy)
				})
			})
		})
	})
	return root
}
