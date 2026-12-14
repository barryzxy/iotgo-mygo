package input

import (
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberInputOptions 调整 NumberInput。
type NumberInputOptions struct {
	// Min、Max 与 Step 管住能敲什么、箭头一次挪多少。
	// Max 为 0 时按 100 算，与其他数字字段的止步处一致。
	Min, Max, Step float64
	// NoStepper 去掉箭头，给那种摆不下它们的小格子用。
	NoStepper bool
	// Placeholder 是空字段显出来的文案，由调用方给。
	Placeholder string
	// Suffix 是画在框里、跟在数字后面的单位：等待的 ms、占比的百分号。
	// 文案由调用方给，它自己不命名任何东西：值仍然只是那个数，
	// 敲进去的、步进的和写回去的都不关单位的事。
	// 空后缀不画任何内容。
	Suffix string
}

// NumberInput 输入数字，并按箭头或按键步进。
//
// NumberField 只在两颗箭头之间滚动。这一件收敲进去的字，端口号、波特率
// 或缩放因子要的就是这个。Label 为字段与两颗箭头命名，供辅助技术读取；
// 它是调用方给的文案，界面上不会为它单独画东西。
//
// Usage:
//
//	box := input.NumberInput("Slave ID", app.Slave, input.NumberInputOptions{
//		Min: 1, Max: 247, Step: 1,
//	})
//	box.Style(style.Width(110))
//	box.OnChange(func() {
//		s.dirty = true
//	})
//
// 落在区间内又能解析的文字立刻生效。只敲了一半的草稿在字段持有焦点时留着，
// 失焦就退回值去。无论哪种，应用设进去的值都会替掉草稿。
func NumberInput(label string, value *ui.Signal[float64], o NumberInputOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(value.Peek()) {
		panic("input: NumberInput needs a finite value")
	}
	if o.Max == 0 && o.Min == 0 {
		o.Max = 100
	}
	if !finite(o.Min) || !finite(o.Max) || o.Min > o.Max || !finite(o.Step) || o.Step < 0 {
		panic("input: NumberInput needs ordered bounds and a step that is not negative")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	t := ui.Untrack(c.Theme)
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	root := numberBase()
	// FocusWithin 放进 Animate 的取值函数里：装配期抄死 border 会让 Watch 读不到任何信号。
	root.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
		if root.FocusWithin() {
			return style.Palette.Accent
		}
		return style.Palette.Border
	}, ui.Snappy).Get))
	// 删空或敲到边界外的那几个字得活着跨过宿主的重装配，否则这一格「删不动」（见 keepDraft）。
	keep := keepDraft(value, func() string { return format(value.Peek()) })
	text := keep.text
	// carried 是字段自己的文字上一次代表的那个数：应用设值会替掉草稿，
	// 字段自己的书写不会。
	carried := ui.NewSignal(value.Peek())
	ui.Watch(value.Get, func(v, was float64) {
		if v == was || v == carried.Peek() {
			return
		}
		carried.Set(v)
		text.Set(format(v))
		keep.note()
	})
	set := func(v float64) {
		v = min(o.Max, max(o.Min, v))
		if v == value.Peek() {
			return
		}
		carried.Set(v)
		value.Set(v)
		root.SetChanged()
	}
	advance := func(delta float64) {
		// 按值与步长所需要的小数位数取整，十分之一的步长才不会
		// 留下一串二进制尾数。
		now := value.Peek()
		v := now + delta
		p := math.Pow10(max(digits(now), digits(o.Step)))
		if finite(v * p) {
			v = math.Round(v*p) / p
		}
		set(v)
		text.Set(format(value.Peek()))
		keep.note()
	}
	root.Children(func() {
		arrow := func(word, glyph string, delta float64, atBound func() bool) {
			b := ui.ButtonBase().Label(word+" "+label).
				Style(style.Padding(theme.ControlPadY(), t.Space(1)), style.TextColor(style.Palette.TextMuted))
			// 哪颗箭头到头了没到头，是每一步都重读的，而不是整行做成时读那一次。
			b.Disabled(func() bool { return atBound() })
			kit.Press(b).Children(func() { ui.Text(glyph) })
			b.OnClick(func() {
				advance(delta)
				sound.Play(sound.Tick)
				kit.Log("NumberInput", "stepped", "value", value.Peek())
			})
		}
		if !o.NoStepper {
			arrow("Decrease", "−", -o.Step, func() bool { return value.Get() <= o.Min })
		}
		field := ui.TextInputBase(text)
		field.Placeholder(o.Placeholder)
		field.Style(style.Grow(1), style.MinWidth(0), style.Padding(theme.ControlPadY(), t.Space(2)))
		field.Label(label)
		field.Range(o.Min, o.Max, value)
		field.Step(o.Step)
		wireChanged(root, field, func() {
			// 只有读得出数字又落在边界内的文字才落定；草稿留在框里，
			// 直到字段放手。
			if v, err := strconv.ParseFloat(strings.TrimSpace(text.Get()), 64); err == nil && finite(v) && v >= o.Min && v <= o.Max {
				set(v)
			}
			// 落定之后立即记账：宿主在 OnChange 里推整页的 key 的话，重装的效果就排在本
			// 回调返场之后，晚一步这一格的草稿就随旧树一起没了。
			keep.note()
		})
		// 箭头就是字段自己的按键，所以搭它的快捷键。
		field.OnShortcut(0, ui.KeyUp, func() { advance(o.Step) })
		field.OnShortcut(0, ui.KeyDown, func() { advance(-o.Step) })
		// 字段失焦或提交时，草稿由它落定的那个值替掉；这两件事旧代码是
		// 每帧轮询的。
		field.OnSubmit(func() { text.Set(format(value.Peek())); keep.note() })
		field.OnFocus(func(on bool) {
			if !on {
				text.Set(format(value.Peek()))
				keep.note()
			}
		})
		if o.Suffix != "" {
			// 画在框里而不是框旁：框保住行分给它的那些宽度，单位不必和
			// 数字抢地方。它守住自己的宽度，所以框太紧时先裁掉的是数字，
			// 而不是那个说明数字含义的单位词。它左右都留内边距而不是贴左，
			// 因为它跟着的数字与它后面那颗箭头都没有自带的间隙。
			kit.Muted(o.Suffix).Style(style.NoShrink(true), style.Padding(0, t.Space(1), 0, t.Space(1)))
		}
		if !o.NoStepper {
			arrow("Increase", "+", o.Step, func() bool { return value.Get() >= o.Max })
		}
	})
	return root
}

// digits 数的是一个数字显示出来有几位小数。
func digits(v float64) int {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
