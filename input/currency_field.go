package input

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CurrencyFieldOptions 调整 CurrencyField。
type CurrencyFieldOptions struct {
	// Currency 是看得见的符号或代码。
	Currency string
}

// CurrencyField 在金额前加货币符号，并在失焦时取到分。
func CurrencyField(label string, value *float64, o CurrencyFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: CurrencyField needs a finite value")
	}
	if o.Currency == "" {
		o.Currency = "$"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			kit.Muted(o.Currency).Style(s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			sig_value := ptrFloat64(value)
			in := ui.NumberInput(sig_value, 0, 1000000000, 0.01).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
			// 1.0.0-beta.16 起 ui.NumberInput 回 *NumberInputElement，而 ui.Element 是结构体
			// 不是接口，所以递进 wireChanged 前要取回内嵌的那一份（OnChange 按 node id
			// 注册在引擎上，从指针调与从内嵌元素调是同一件事）。
			wireChanged(root, in.Element, nil)
			// 把金额取到分是「离开字段」这件事做的，在 1.0 里这是个事件：
			// 从一个只跑一趟的视图里去轮询，它永远不会发生。
			in.OnFocus(func(on bool) {
				if !on {
					sig_value.Set(math.Round(sig_value.Get()*100) / 100)
				}
			})
		})
	})
}
