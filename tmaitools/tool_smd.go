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

// 这一件读的是贴片电阻瓷芯上那三位字，也往回写：给一个阻值，报它能被印成哪几种码。
//
// 一格吃两种输入是故意的——「这颗是几」与「该订一颗什么样的」常常是同一次翻 datasheet，
// 分成两格就会让人先在心里把 472 换成 4.7 k 再打进另一格。所以这里不问方向，只把四种
// 写法一起摊开：数出来的阻值、三位码、四位码、带 R 的那一种，摆不出的那行不画。
//
// 倍率位为负的情况（4.7 Ω、0.47 Ω）压根没有数字码可写，只能印 R；这也正是「四位码的
// 0 是倍率而不是小数」那句话说到底的地方。

// smdOhms 把框里那一串字读成阻值：全是数字就走丝印码的读法，否则交出色环那件 parseOhms。
//
// 一两位没有倍率位，按欧姆自己收（盒子里真有人拿 22 表示 22 Ω）；三两位是尾数、末位是十的幂，
// 于是 472 是 4.7 kΩ 而 4721 是同一颗的 1% 版本。全零的四种写法都是跳线，读成 0。
//
// 不放大写字母：4R7 与 0M5 是两个数，parseOhms 靠大小写区分毫与兆，先 upper 就把那格
// 分流器读成了 500 kΩ。EIA-96 那种两位数字加一个字母（01A）落不进这里的任何一种，
// 由 parseOhms 报错——猜一个量级比说「读不出」危险得多。
func smdOhms(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	if t == "" {
		return 0, fmt.Errorf("tmaitools: empty code")
	}
	digitsOnly := true
	for i := 0; i < len(t); i++ {
		if t[i] < '0' || t[i] > '9' {
			digitsOnly = false
			break
		}
	}
	if !digitsOnly {
		return parseOhms(text)
	}
	if strings.Trim(t, "0") == "" {
		return 0, nil
	}
	switch len(t) {
	case 1, 2:
		return numOhms(t, text)
	case 3, 4:
		exp, _ := strconv.Atoi(t[len(t)-1:])
		mant, _ := strconv.Atoi(t[:len(t)-1])
		return float64(mant) * math.Pow(10, float64(exp)), nil
	}
	return 0, fmt.Errorf("tmaitools: %q is not a code length", text)
}

// smdMark 把一个阻值写成 sig+1 位的数字码，写不出来就回空串——空串是「这一行不画」，
// 不是「这个数是零」。
//
// 装不下有两种：倍率是负的（4.7 Ω 只能印 4R7），以及那一位数在本档里根本没有（4.73 kΩ
// 在三位码上要么是 472 要么是 473，都不是它）。后者回空串而不是四舍五入，是因为这一件
// 常被拿去核对丝印：印着 472 的替换料写成「就是 4.73 k」是把人往错的那一盘料上支。
func smdMark(v float64, sig int) string {
	if v == 0 {
		return strings.Repeat("0", sig+1)
	}
	if v < 0 {
		return ""
	}
	exp := int(math.Floor(math.Log10(v))) - (sig - 1)
	if exp < 0 || exp > 9 {
		return ""
	}
	mant := math.Round(v / math.Pow(10, float64(exp)))
	if mant >= math.Pow(10, float64(sig)) {
		mant /= 10
		exp++
		if exp > 9 {
			return ""
		}
	}
	if math.Abs(mant*math.Pow(10, float64(exp))-v) > v*1e-9 {
		return ""
	}
	head := strconv.FormatInt(int64(mant), 10)
	if len(head) < sig {
		head = strings.Repeat("0", sig-len(head)) + head
	}
	return head + strconv.Itoa(exp)
}

// smdR 是 R 顶替小数点的那一种写法，只在 0.01 Ω 到 99.9 Ω 之间给得出。
//
// 往上不给：100 Ω 起人人都印数字码，写「100R0」反而像是自己刻的。R 之后那串零削掉，
// 但一个不剩时留一位（1 Ω 写作 1R0，不是 1R——料盘上找不到 1R 这种印法）。
func smdR(v float64) string {
	if v <= 0 || v >= 100 {
		return ""
	}
	exp := int(math.Floor(math.Log10(v)))
	mant := math.Round(v / math.Pow(10, float64(exp-2)))
	if mant >= 1000 {
		mant /= 10
		exp++
	}
	head := strconv.FormatInt(int64(mant), 10)
	pos := exp + 1
	if pos > 3 {
		return head + strings.Repeat("0", pos-3) + "R"
	}
	if pos == 3 {
		return head + "R"
	}
	if pos <= 0 {
		head = strings.Repeat("0", -pos) + head
		return smdTrimR("R" + head)
	}
	return smdTrimR(head[:pos] + "R" + head[pos:])
}

// smdTrimR 削掉 R 后面那些抹平的零，至少留一位。
func smdTrimR(t string) string {
	tail := strings.TrimRight(t[strings.IndexByte(t, 'R')+1:], "0")
	if tail == "" {
		tail = "0"
	}
	return t[:strings.IndexByte(t, 'R')+1] + tail
}

// smdComplain 把框里那串字换成宿主那一句报错。空着不算错：那是还没开始打。
func smdComplain(text string, o SmdCodeToolOptions) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	if _, err := smdOhms(text); err != nil {
		return o.Bad
	}
	return ""
}

// SmdCodeToolOptions 是贴片码那一件的说法位。
type SmdCodeToolOptions struct {
	// Input 是那一格码的标题，Value 是读出的阻值，三种码各占一行。
	Input, Value, Three, Four, RMark string
	// Copy 是每行末尾那颗钮的字，Bad 是「这一串读不成丝印码」。
	Copy, Bad string
	// Hint 是那句「三位是 5%、四位是 1%、000 是跳线」的交代，整句由宿主给，留空就不画。
	Hint string
}

// SmdCodeTool 把贴片丝印码读成阻值，并把一个阻值写成它剩下的那几种码。
//
// 那一串字归宿主：那是人正在翻的那盘料上的印字，换一页也该还在。四行读数全是现算的，
// 不回写、也不替人把码规范化——框里那串「472」与「4R7」是两种不同的印法，抹平成一种
// 就看不出手上这颗是 5% 还是 1% 的档了。
func SmdCodeTool(label string, code *string, o SmdCodeToolOptions) ui.Element {
	if label == "" || code == nil {
		panic(fmt.Sprintf("tmaitools: SmdCodeTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "SMD code")
	word(&o.Value, "Resistance")
	word(&o.Three, "3 digit")
	word(&o.Four, "4 digit")
	word(&o.RMark, "R marking")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a code (472, 4R7, 000)")

	src := kit.MirrorPtr(code)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(smdComplain(v, o)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 读不出来就整排撤掉：一行「0 Ω」配着人刚打了一半的「4」比不画更让人以为
			// 这颗是跳线。三种码各问自己那行——4.7 Ω 只有 R 那一种写法，硬摆两行空白
			// 会教人以为三位码也能表示小数。
			ui.Show(func() bool { _, err := smdOhms(src.Get()); return err == nil }, func() {
				ohm := func() float64 { got, _ := smdOhms(src.Get()); return got }
				readout(o.Value, func() string { return ohmText(ohm()) }, o.Copy)
				ui.Show(func() bool { return smdMark(ohm(), 2) != "" }, func() {
					readout(o.Three, func() string { return smdMark(ohm(), 2) }, o.Copy)
				})
				ui.Show(func() bool { return smdMark(ohm(), 3) != "" }, func() {
					readout(o.Four, func() string { return smdMark(ohm(), 3) }, o.Copy)
				})
				ui.Show(func() bool { return smdR(ohm()) != "" }, func() {
					readout(o.RMark, func() string { return smdR(ohm()) }, o.Copy)
				})
			})
		})
	})
	return root
}
