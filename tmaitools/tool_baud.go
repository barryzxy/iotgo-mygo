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

// 这一件算的是拿一颗固定晶振去凑一个波特率：分频只能是整数，凑不正好就有误差，
// 而误差要沿着整帧累加——能不能收得住取决于最后一位还落不落得进那半个位。

// baudOvers 是 UART 每位采样几次的那几档。
//
// 8x/16x/32x 是片上外设真会有的三档（16x 是绝大多数，8x 见于高速口，32x 见于过采样降噪）。
// 不给 4x 与更低的：那位计数一少，接收器就采不到位中间那一点，讨论误差没有意义。
var baudOvers = []int{8, 16, 32}

// baudOversClamp 把宿主的档位收成那三档之一，零值与越界退 16——那是默认那一档。
func baudOversClamp(n int) int {
	for _, got := range baudOvers {
		if got == n {
			return n
		}
	}
	return 16
}

// baudBitsClamp 只挡下界：小于 2 意味着连起始位都没算进去，那是填错，退成 8N1 那十个位。
//
// 不设上界：真要有人写 9000，那句「末位偏移」会大到让他明白发生了什么，比悄悄把数改成 10
// 诚实——被改掉的输入框是这一件最不该做的一件事。
func baudBitsClamp(n int) int {
	if n < 2 {
		return 10
	}
	return n
}

// baudBitsBad 认那一格是不是打了字又打成了非整数：空草稿不算错（那只是还没打字），
// 小于 2 的也不算错（钳位把它写成 10 并回填那一格，人看得见改了什么）。
//
// 这一条是给报错用的：位数那一格读不出整数时宿主不动，四行照旧按上一帧的位数算，
// 一句红字都不报就成了「我打成这样你还给我数」。
func baudBitsBad(text string) bool {
	if blank(text) {
		return false
	}
	_, err := strconv.Atoi(strings.TrimSpace(text))
	return err != nil
}

// baudDivider 是最近的那个整数分频：理想值四舍五入，最小的也钉在 1（分频器没有第 0 档）。
//
// 取整而不是向上取整：目标是「最接近」，向上取整会把 115200 主动降成 57600 那一档去。
// 时钟低到连 1 都凑不出目标时，回 1 让「实际」与「误差」两行去说这件事，比报一个错有用——
// 人看见 8 MHz 的 16x 只能到 500000 波特，自然就明白要换过采样档位。
func baudDivider(clockMHz, target float64, overs int) int {
	if !aboveZero(clockMHz) || !aboveZero(target) {
		return 0
	}
	n := int(math.Round(clockMHz * 1e6 / (float64(baudOversClamp(overs)) * target)))
	if n < 1 {
		return 1
	}
	return n
}

// baudActual 是那个整数分频真正给出的波特率。分频为 0（读不出数）时回 0，调用方都在
// ui.Show 那一段里，不会拿它去除。
func baudActual(clockMHz float64, overs, div int) float64 {
	if !aboveZero(clockMHz) || div <= 0 {
		return 0
	}
	return clockMHz * 1e6 / (float64(baudOversClamp(overs)) * float64(div))
}

// baudError 是实际相对目标的偏差，按百分数给。目标读不出正数时回 0——那一档没有读数可报。
func baudError(clockMHz, target float64, overs, div int) float64 {
	if !aboveZero(target) {
		return 0
	}
	return (baudActual(clockMHz, overs, div) - target) / target * 100
}

// baudDrift 是把那点比例误差摊到整帧末位之后的相位偏移，单位是「位」。
//
// 量到 bits-0.5 而不是 bits：接收器采的是最后一位的中间，那已经是第 bits-0.5 个位边界。
// 这一句是这一件存在的理由——2 % 的误差在 10 位帧上摊成 0.19 位（还收得住），帧拉到
// 11 位就摊成 0.21 位：同一个百分比，越长的帧越吃不住，只看那一个数说不清这一档会不会破帧。
func baudDrift(errPct float64, bits int) float64 {
	return math.Abs(errPct) / 100 * (float64(baudBitsClamp(bits)) - 0.5)
}

// baudText 写成削掉末尾零的一位小数：115200 不该显示成「115200.0」，而 115200.3 里那一位
// 小数正是人要比对的差别（与 twoText 同一套削零写法，只差留几位）。
func baudText(v float64) string {
	t := strings.TrimRight(strconv.FormatFloat(v, 'f', 1, 64), "0")
	return strings.TrimSuffix(t, ".")
}

// BaudToolOptions 是波特率误差那一件的说法位。
type BaudToolOptions struct {
	// Clock 与 Target 是两格输入的标题（MHz 与 bps 写在标题里），Oversampling 是采样档位
	// 那一排的名字，Bits 是一帧位数那一格的标题。那几颗钮的脸是纯数字，不占说法位。
	Clock, Target, Oversampling, Bits string
	// Divider 是取到的整数分频，Actual 是它真正给出的波特率，Error 是相对目标的偏差，
	// Drift 是摊到整帧末位的相位偏移。四行都是现算的读数。
	Divider, Actual, Error, Drift string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，
	// Wide 是「读得出来，但这一帧的末位会错开半个位以上」——前者改框里的字，后者换晶振
	// 或换过采样档位。
	Copy, Bad, Wide string
	// Hint 是那句「误差按整帧累积」的交代，整句由宿主给，留空就不画。
	Hint string
}

// BaudTool 按时钟、目标波特率与每位采样数算最接近的整数分频，并摊开它带来的误差。
//
// 两格数字与那两档选择都归宿主：那是手上这块板的晶振与这台设备约定的波特率，换一页也该还在。
// 四行读数全是现算的，不写回任何一格。
//
// 一帧位数吃宿主的整数绑定：那是协议里数得出来的整数，写成 10.5 位没有意义，所以那一格
// 只认整数字，认不得的报 Bad。
func BaudTool(label string, clockMHz, target *float64, overs, bits *int, o BaudToolOptions) ui.Element {
	if label == "" || clockMHz == nil || target == nil || overs == nil || bits == nil {
		panic(fmt.Sprintf("tmaitools: BaudTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Clock, "Clock (MHz)")
	word(&o.Target, "Target (bps)")
	word(&o.Oversampling, "Oversampling")
	word(&o.Bits, "Bits per frame")
	word(&o.Divider, "Divider")
	word(&o.Actual, "Actual")
	word(&o.Error, "Error")
	word(&o.Drift, "End-of-frame drift")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Wide, "the last bit would land past half a bit")

	*overs = baudOversClamp(*overs)
	*bits = baudBitsClamp(*bits)
	clk := kit.MirrorPtr(clockMHz)
	baud := kit.MirrorPtr(target)
	os := kit.MirrorPtr(overs)
	frame := kit.MirrorPtr(bits)
	// 草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	clkT := ui.NewSignal(numEcho(*clockMHz))
	baudT := ui.NewSignal(numEcho(*target))
	frameT := ui.NewSignal(strconv.Itoa(*bits))
	bad := ui.NewSignal("")

	// ready 是「算得出四行读数」那一条判据：两格数字都得是正数，位数已由钳位挡掉小于 2 的。
	ready := func() bool { return aboveZero(clk.Get()) && aboveZero(baud.Get()) }
	// errNow 把当前这几格摊成误差。它只在 note 里用，而 note 只从事件回调跑——全程 Peek，
	// 一次都不订阅：那几句红字不需要为它重画别的什么。
	errNow := func() float64 {
		div := baudDivider(clk.Peek(), baud.Peek(), os.Peek())
		return baudError(clk.Peek(), baud.Peek(), os.Peek(), div)
	}
	note := func() {
		switch {
		case !aboveZero(clk.Peek()) || !aboveZero(baud.Peek()):
			bad.Set(o.Bad)
		case baudBitsBad(frameT.Peek()):
			bad.Set(o.Bad)
		case baudDrift(errNow(), frame.Peek()) >= 0.5:
			bad.Set(o.Wide)
		default:
			bad.Set("")
		}
	}
	// typeIn 与 hostIn 与分压、限流那两件同一条口径：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着。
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
	ui.Watch(clk.Get, hostIn(clkT, clk))
	ui.Watch(baud.Get, hostIn(baudT, baud))
	// 换采样档位要重算分频与实际：那两行都挂在 os 上，所以这一路只重报一句错。
	ui.Watch(os.Get, func(int, int) { note() })
	// 位数那一格只吃整数：认不得的数留着不改宿主（把 115200 算成 8 位帧比不改更坏）。
	ui.Watch(frame.Get, func(v, _ int) {
		if got, err := strconv.Atoi(frameT.Peek()); err != nil || got != v {
			frameT.Set(strconv.Itoa(v))
		}
		note()
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Clock, func() { fieldText(clkT, o.Clock).OnChange(typeIn(clkT, clk)) })
			face(o.Target, func() { fieldText(baudT, o.Target).OnChange(typeIn(baudT, baud)) })
			face(o.Oversampling, func() {
				picker("tmaitools-baud-overs", []string{"8x", "16x", "32x"}, baudOvers, os,
					func(n int) { os.Set(n) })
			})
			face(o.Bits, func() {
				fieldText(frameT, o.Bits).OnChange(func() {
					if n, err := strconv.Atoi(strings.TrimSpace(frameT.Peek())); err == nil {
						frame.Set(baudBitsClamp(n))
					}
					note()
				})
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			ui.Show(ready, func() {
				// 分频那一整数是这一件的中间量，四行都要用它：包成闭包才每行现问，
				// 存成变量会在装配那一轮冻住（与限流那件同一条理由）。
				div := func() int { return baudDivider(clk.Get(), baud.Get(), os.Get()) }
				readout(o.Divider, func() string { return strconv.Itoa(div()) }, o.Copy)
				readout(o.Actual, func() string { return baudText(baudActual(clk.Get(), os.Get(), div())) }, o.Copy)
				readout(o.Error, func() string { return trimUnit(baudError(clk.Get(), baud.Get(), os.Get(), div())) + " %" }, o.Copy)
				readout(o.Drift, func() string {
					return trimUnit(baudDrift(baudError(clk.Get(), baud.Get(), os.Get(), div()), frame.Get())) + " bit"
				}, o.Copy)
			})
		})
	})
	return root
}
