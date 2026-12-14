package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberFieldOptions 调整 NumberField。
type NumberFieldOptions struct {
	// Min、Max 与 Step 限制键盘带来的变化。
	Min, Max, Step float64
}

// NumberField 有箭头、按键与滚动着的数字。
func NumberField(label string, value *float64, o NumberFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: NumberField needs a finite value")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if o.Max == 0 {
		o.Max = 100
	}
	if !finite(o.Min) || !finite(o.Max) || !finite(o.Step) || o.Step <= 0 || o.Min > o.Max {
		panic("input: NumberField needs a valid range and step")
	}
	t := ui.Untrack(c.Theme)
	root := numberBase().Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.AlignSelf(s.Start))
	root.Children(func() {
		num := ptrFloat64(value)
		decrease := ui.ButtonBase()
		decrease.Label("Decrease " + label)
		decrease.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(decrease).Children(func() { ui.Text("−") })
		// 读数跟着值走，而值是箭头在挪的：摆在视图体里算，它就会一直
		// 停在字段刚打开时的那个数。
		ui.Dynamic(func() {
			kit.Numeric(i18n.FormatNumber(c.Region().Get().FormatLocale(c.Locale()), num.Get(), i18n.NumberOptions{MaxFractionDigits: stepDigits(o.Step)})).Style(s.Padding(t.Space(1), t.Space(2)))
		})
		increase := ui.ButtonBase()
		increase.Label("Increase " + label)
		increase.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
		kit.Press(increase).Children(func() { ui.Text("+") })
		wireStepper(root, decrease, increase, func(dir float64) {
			next := min(o.Max, max(o.Min, num.Peek()+dir*o.Step))
			if next == num.Peek() {
				return
			}
			num.Set(next)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("NumberField", "changed", "value", next)
		})
	})
	return root
}

// stepDigits 返回显示一个步长所需的小数位数。
func stepDigits(step float64) int {
	text := strconv.FormatFloat(step, 'f', -1, 64)
	_, fraction, found := strings.Cut(text, ".")
	if !found {
		return 0
	}
	return len(strings.TrimRight(fraction, "0"))
}
