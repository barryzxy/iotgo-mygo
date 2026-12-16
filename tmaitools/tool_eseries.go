package tmaitools

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件回答的是拣料时那一句：手上要 6.8 k，标准档里最近的一颗是几、差了多少。
//
// LED 那一件只往上取一颗，因为限流电阻宁大勿小；这里两头都给，因为要 6.8 k 的人多半在
// 算分压比、上拉阻值或 RC 转折频率——那些场合偏低与偏高是两个不同的后果，替人挑一边
// 就是替人挑后果。取到的是同一个数时「偏差」那一行写 ±0%，那正是这一件最想要的答复。
//
// 档位表与往上取那一半都借 LED 那一件的：E6/E12/E24 是同一张表，两处各留一份迟早会
// 被改得不一样。

// esBelow 取那一档里不大于 v 的最标准值：先定量级，再在尾数里往前找，本档找不到就退一位量级。
//
// 与 ledUp 对称，判据多留了一点浮点余量——4.7 k 是从 4.7×10³ 除回来的，差一个 ulp 就会
// 被判成「比 4.7 大」而退到 4.3，那正好是这一件最不该答错的那一档（自己就是标准值）。
func esBelow(table []float64, v float64) float64 {
	if v <= 0 {
		return 0
	}
	exp := math.Floor(math.Log10(v))
	for round := 0; round < 2; round++ {
		base := math.Pow(10, exp-float64(round))
		var best float64
		for _, m := range table {
			if got := m * base; got <= v*(1+1e-9) && got > best {
				best = got
			}
		}
		if best > 0 {
			return best
		}
	}
	return v
}

// esNearest 取两头里离得近的那一颗，平手时取高的那一边——与 ledUp 同一条理由：
// 电阻大一点只是让电流小一点，小一点则可能让谁过流。
func esNearest(table []float64, v float64) float64 {
	lo, hi := esBelow(table, v), ledUp(table, v)
	if lo <= 0 {
		return hi
	}
	if math.Abs(hi-v) <= math.Abs(v-lo) {
		return hi
	}
	return lo
}

// esDevText 把「取到的这颗比要的多算了几成」写成一个数。
//
// 按所需值而不是按标准值算分母：人问的是「我要 6.8 k，买了 6.8 k 会差多少」，
// 而 0.05% 以内一律抹成 ±0%——那是浮点边角，不是真差这么多。
func esDevText(v, std float64) string {
	if v <= 0 || std <= 0 {
		return ""
	}
	d := (std - v) / v * 100
	switch {
	case math.Abs(d) < 0.05:
		return "±0%"
	case d > 0:
		return fmt.Sprintf("+%.1f%%", d)
	}
	return fmt.Sprintf("-%.1f%%", -d)
}

// ESeriesToolOptions 是标准档取整那一件的说法位。
type ESeriesToolOptions struct {
	// Input 是要的那个阻值，Series 是档位那排钮的标题。E6、E12、E24 是标准号，
	// 两种语言里写的是同一串，所以它们不必过宿主的钩子。
	Input, Series, E6, E12, E24 string
	// Standard 是就近取到的那颗，Below 与 Above 是它左右那一档，Dev 是那颗的偏差。
	Standard, Below, Above, Dev string
	// Copy 是每行末尾那颗钮的字，Bad 是「这一格读不出阻值」。
	Copy, Bad string
	// Hint 是那句「每一档按十倍重复」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ESeriesTool 把一个阻值放到所选的 E 档里，报出它左右那一档、就近的那颗与差了多少。
//
// 阻值与档位都归宿主：前者是算到一半的那个需求，后者是仓库里到底有什么料——两者都不是
// 这一件能替人决定的。四行读数全是现算的，绝不写回输入格：把「6.8 k」塞回那一格，
// 人下一轮就再也看不出自己要的其实是 6.65 k。
func ESeriesTool(label string, value *float64, series *int, o ESeriesToolOptions) ui.Element {
	if label == "" || value == nil || series == nil {
		panic(fmt.Sprintf("tmaitools: ESeriesTool %q needs a label and both bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Needed")
	word(&o.Series, "Series")
	word(&o.E6, "E6")
	word(&o.E12, "E12")
	word(&o.E24, "E24")
	word(&o.Standard, "Standard")
	word(&o.Below, "One step below")
	word(&o.Above, "One step above")
	word(&o.Dev, "Deviation")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a resistance (4.7k, 4k7, 10R)")

	*series = ledSeriesClamp(*series)
	ohm := kit.MirrorPtr(value)
	sel := kit.MirrorPtr(series)
	// 框里那串草稿是本件自己的态：打到「4k」还差后半截时不该把上一档的数冲掉。
	text := ui.NewSignal(ohmText(*value))
	bad := ui.NewSignal("")
	ui.Watch(ohm.Get, func(v, _ float64) {
		text.Set(ohmText(v))
		// 报错按数而不是按框里那串字问：宿主在别处改了值，框会被上面那条重写，
		// 但那一路没有 OnChange 经过，不在这儿问就没人替它说「读不出阻值」。
		bad.Set(esComplain(v, o))
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					v, err := parseOhms(text.Peek())
					if err != nil {
						bad.Set(o.Bad)
						return
					}
					// 只写回宿主那一份数：上面那条 Watch 会把规范形态的字放回框里，
					// 于是「4,7K」落回「4.7 kΩ」，四行读数与复制用的是同一个数。
					ohm.Set(v)
				})
			})
			face(o.Series, func() {
				picker("tmaitools-eseries-series", []string{o.E6, o.E12, o.E24},
					[]int{6, 12, 24}, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 读不出阻值就四行一起撤掉：留一行上一档的数比不留更让人以为自己那格填对了
			// ——「kk」那串打进去时宿主仍是 4.7 k，只问宿主就看不出框里已经变了。
			// 档位在这里必须 Get——换档要重算这三颗标准值。
			ui.Show(func() bool {
				_, err := parseOhms(text.Get())
				return err == nil && ohm.Get() > 0
			}, func() {
				tab := func() []float64 { return ledTable(ledSeriesClamp(sel.Get())) }
				readout(o.Standard, func() string { return ohmText(esNearest(tab(), ohm.Get())) }, o.Copy)
				readout(o.Dev, func() string { return esDevText(ohm.Get(), esNearest(tab(), ohm.Get())) }, o.Copy)
				readout(o.Below, func() string { return ohmText(esBelow(tab(), ohm.Get())) }, o.Copy)
				readout(o.Above, func() string { return ohmText(ledUp(tab(), ohm.Get())) }, o.Copy)
			})
		})
	})
	return root
}

// esComplain 问的是「这个数落不进档位表吗」。零与负数报同一句：0 Ω 是跳线，
// 它在任何一档里都取不到「左右那一档」，说「读不出阻值」比说「太小」诚实。
func esComplain(v float64, o ESeriesToolOptions) string {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return o.Bad
	}
	return ""
}
