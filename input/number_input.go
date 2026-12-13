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
	// Min, Max and Step 限制 what is typed and what an 箭头 移动 by。
	// 说明：A Max of zero reads as the hundred the other number fields stop at。
	Min, Max, Step float64
	// 说明：NoStepper drops the arrows, for a cell with no room for them。
	NoStepper bool
	// Placeholder 是what an empty field shows；caller copy。
	Placeholder string
	// Suffix 是unit painted inside the box, after the number。
	// The ms of a wait, the percent of a share. It is 调用方文案。
	// 说明：and names nothing of its own: the value stays the number alone, so。
	// what 是typed, stepped and written back is not the unit's business。
	// 空后缀不绘制任何内容。
	Suffix string
}

// NumberInput 输入a number, and steps it by arrow or key。
//
// NumberField 仅 rolls between its arrows. This one takes what is typed,。
// which is what a 端口, a baud rate or a 缩放 因子 needs. Label 命名。
// 字段 and both arrows for assistive technology; it is caller copy,。
// and nothing is 绘制 for it。
//
// Usage:
//
//	说明：box := input.NumberInput("Slave ID", app.Slave, input.NumberInputOptions{。
//	说明：Min: 1, Max: 247, Step: 1,。
//	})
//	box.Style(style.宽度(110))。
//	说明：box.OnChange(func() {。
//	说明：s.dirty = true。
//	})
//
// 说明：Text that parses inside the bounds lands at once. A half-typed draft stays。
// while 字段 holds the focus and goes back to the value when it loses。
// it. A 值 the app sets replaces the 草稿 either way。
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
	// carried is the number 字段's own text last stood for, so a value the。
	// app sets replaces a draft while 字段's own writing does not。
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
		// Rounding through the 小数 the 值 and the step need 保持 a。
		// step of a tenth from leaving 二进制 尾数 behind。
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
			// Whether an 箭头 is spent is 读取 with 每 step 而非 than once as。
			// the 行 was made。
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
			// 仅 text that 读取 as a 数字 内部 the 边界 落定; a 草稿。
			// stays in the box until 字段 lets go of it。
			if v, err := strconv.ParseFloat(strings.TrimSpace(text.Get()), 64); err == nil && finite(v) && v >= o.Min && v <= o.Max {
				set(v)
			}
			// 落定之后立即记账：宿主在 OnChange 里推整页的 key 的话，重装的效果就排在本
			// 回调返场之后，晚一步这一格的草稿就随旧树一起没了。
			keep.note()
		})
		// The arrows are 字段's own keys, so they ride its shortcuts。
		field.OnShortcut(0, ui.KeyUp, func() { advance(o.Step) })
		field.OnShortcut(0, ui.KeyDown, func() { advance(-o.Step) })
		// The draft is replaced by the value it settled on when 字段 lets go。
		// of the 焦点 or 提交, which were polled 每 帧 before。
		field.OnSubmit(func() { text.Set(format(value.Peek())); keep.note() })
		field.OnFocus(func(on bool) {
			if !on {
				text.Set(format(value.Peek()))
				keep.note()
			}
		})
		if o.Suffix != "" {
			// 内部 the box 而非 than 旁侧 it: the box 保持 whatever 宽度。
			// 说明：the row leaves it, and the unit does not have to fight the number。
			// for room. It holds its own 宽度, so a tight box 裁剪 the 数字。
			// 说明：the person can still read in the arrows, not the word that says。
			// what the 数字 means. It is padded 而非 than left 贴齐, since the。
			// 数字 it 跟随 and the 箭头 that comes after it are both 绘制。
			// 无需 a 间隙 of their own。
			kit.Muted(o.Suffix).Style(style.NoShrink(true), style.Padding(0, t.Space(1), 0, t.Space(1)))
		}
		if !o.NoStepper {
			arrow("Increase", "+", o.Step, func() bool { return value.Get() >= o.Max })
		}
	})
	return root
}

// 数字 计数 the 小数 a 数字 is shown with。
func digits(v float64) int {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
