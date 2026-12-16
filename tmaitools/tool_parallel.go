package tmaitools

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是一串电阻并联后的合计：分压网络里并了几颗、LED 串上并了均压电阻、
// 或者手上只有一盒 E24 而需要一个凑出来的阻值，问的都是同一条式子。
//
// 输入是一串字而不是一排格子：并联的颗数事先不知道，摆三格就永远只有三颗能用，
// 而贴一列 BOM 进来才是这一件最常发生的事。代价是逗号得让给分隔符——欧洲图纸里
// 「4,7」的那颗在这儿会被读成两颗，所以「读到几颗」那一行是必需的，不是装饰。

// parallelSplit 把那一串字切成若干项：逗号、分号与任何空白（含换行）都算分隔符，
// 因为抄自 datasheet 的一列阻值四种写法都会带进来。
func parallelSplit(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == ';' || unicode.IsSpace(r)
	})
}

// parallelOhms 逐项按色环那一件的读法解析，回读到的阻值与第一个读不出的那一项。
//
// 认出坏项之后仍把剩下的扫完：那一串读得出的数要撑住「读到几颗」，而坏的那一项要留给
// 报错——这一件最贵的错是数错了颗数（把 4,7 当成一颗，或漏了一个逗号），只报「有一项不对」
// 而让人自己重数是不够的。
func parallelOhms(text string) ([]float64, string) {
	var vals []float64
	var bad string
	for _, tok := range parallelSplit(text) {
		v, err := parseOhms(tok)
		if err != nil {
			if bad == "" {
				bad = tok
			}
			continue
		}
		vals = append(vals, v)
	}
	return vals, bad
}

// parallelOf 是 n 颗并联的合计：1/Σ(1/R)。少于一颗不算——只有一项时「并联」就是它自己，
// 摆那一行只会让人以为工具把两件事混成了一个数。
//
// 合计必然低于最小的那一颗，这是这一件最好用的自检：读出一个比手上最小那颗还大的数，
// 就说明分母里少加了一项。
func parallelOf(vals []float64) float64 {
	if len(vals) < 2 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		if !aboveZero(v) {
			return 0
		}
		sum += 1 / v
	}
	if sum <= 0 {
		return 0
	}
	return 1 / sum
}

// seriesOf 是同一串字串起来的合计。摆在这里不是凑数：并与串差着好几个数量级，
// 而把「或」想成「与」的人从并联那一行看不出来——两行并排才能对出方向。
func seriesOf(vals []float64) float64 {
	var sum float64
	for _, v := range vals {
		if !aboveZero(v) {
			return 0
		}
		sum += v
	}
	return sum
}

// parallelComplain 把那一串字换成宿主那两句话之一：先问读不读得出阻值，再问够不够两颗。
//
// 顺序是有讲究的——「10k, 2」那串里最后那位才打到一半，这时候说「至少两颗」是把人往
// 逗号那边支走，而该说的只有「这一项读不出阻值」。一项都没打不算错：那是还没开始写。
func parallelComplain(text string, o ParallelToolOptions) string {
	vals, bad := parallelOhms(text)
	if bad != "" {
		return o.Bad
	}
	switch len(vals) {
	case 0:
		return ""
	case 1:
		return o.Few
	}
	return ""
}

// ParallelToolOptions 是串并联那一件的说法位。
type ParallelToolOptions struct {
	// Input 是那一格列表的标题，Parallel 与 SeriesTotal 是两种合计，Read 是读到几颗。
	// Read 单列一行是故意的：那是「我把小数逗号写成两个数了没」唯一看得见的证据。
	Input, Parallel, SeriesTotal, Read string
	// Copy 是每行末尾那颗钮的字，Bad 是「这一项读不成阻值」，Few 是「只读到一颗」。
	Copy, Bad, Few string
	// Hint 是那句「小数写点、逗号留给分隔」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ParallelTool 把一串阻值同时按并联与串联合计，并报出读到了几颗。
//
// 那一串字归宿主：那是手上这张单子，换一页也该还在。三行读数全是现算的，不回写、
// 也不替人把合计塞回列表——并联出来那颗常常买不到，写回去反而盖掉了原始的一列。
func ParallelTool(label string, text *string, o ParallelToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("tmaitools: ParallelTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Resistances")
	word(&o.Parallel, "Parallel")
	word(&o.SeriesTotal, "Series total")
	word(&o.Read, "Resistors read")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a resistance (4.7k, 4k7, 10R)")
	word(&o.Few, "write at least two resistances")

	src := kit.MirrorPtr(text)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(parallelComplain(v, o)) })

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
			// 有一项读不出、或只读到一颗，就三行一起撤掉：半列合计比不留更危险——
			// 「4.7k, 10k, kk」会算出一个看着完全正经的 3.197 kΩ。
			ui.Show(func() bool {
				got, miss := parallelOhms(src.Get())
				return miss == "" && len(got) >= 2
			}, func() {
				// 那一份列表要算三遍（并、串、还有颗数），但它不是跨帧的态：存成变量
				// 会在装配那一轮冻住，包成闭包才每行都从信号现问（与分压那件同一口径）。
				vals := func() []float64 { got, _ := parallelOhms(src.Get()); return got }
				readout(o.Parallel, func() string { return ohmText(parallelOf(vals())) }, o.Copy)
				readout(o.SeriesTotal, func() string { return ohmText(seriesOf(vals())) }, o.Copy)
				readout(o.Read, func() string { return strconv.Itoa(len(vals())) }, o.Copy)
			})
		})
	})
	return root
}
