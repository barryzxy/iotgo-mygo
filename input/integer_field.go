package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IntegerFieldOptions 调整 IntegerField。
type IntegerFieldOptions struct {
	// Min and Max 限制 the 值。
	Min, Max int
	// Step 是what an arrow moves by；1 when empty。
	Step int
	// NoLabel 不画框上方那一行字段名：label 仍然是件与两颗箭头的无障碍名，只是不再
	// 占一行——工具条那种一行摆完的格子靠它上到同一条脸高。
	NoLabel bool
	// Help and Error 是调用方文案。
	Help, Error string
}

// IntegerField 输入a whole number and nudges it by step。
//
// label 是调用方文案：它命名框与两颗箭头，并且（除非 NoLabel）画在框上方。
//
// 框里还没落回字段的那几个字（删空的、越界的）在这一件被重装配时留着：宿主把整页包
// 在 DynamicOn 里、每敲一键推一次 key 是常见写法，件假设了「重装即重置」的话，那个人人
// 都会做的「全删了重打」就变成了「删不动」。
func IntegerField(label string, value *int, o IntegerFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: IntegerField needs a value")
	}
	if o.Step < 0 || o.Min > o.Max {
		panic("input: IntegerField needs a valid range and step")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// 不是 ui.NewSignal：那一格的新信号只认字段当时的值，跨不过宿主的那一轮重装（见 keepDraft）。
	keep := keepDraft(value, func() string { return strconv.Itoa(*value) })
	text := keep.text
	focused := ui.NewSignal[bool](false)
	return root.Children(func() {
		if !o.NoLabel {
			ui.Text(label).Style(s.FontWeight(500))
		}
		field := numberBase()
		push := func(n int) {
			if n == *value {
				return
			}
			*value = n
			text.Set(strconv.Itoa(n))
			keep.note()
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("IntegerField", "changed", "value", n)
		}
		field.Children(func() {
			decrease := ui.ButtonBase()
			decrease.Label("Decrease " + label)
			// 纵向内衬走 theme.ControlPadY：按钮、输入框、下拉都按这一档排，
			// 一行摆在一起才落在同一条上下线上（见 appkit 的 faces_test）。
			decrease.Style(s.Padding(theme.ControlPadY(), t.Space(1)), s.TextColor(s.Palette.TextMuted))
			kit.Press(decrease).Children(func() { ui.Text("−") })
			typed := ui.TextInputBase(text)
			typed.Style(s.Grow(1), s.MinWidth(0), s.Padding(theme.ControlPadY(), t.Space(2)))
			typed.Label(label)
			typed.OnFocus(func(on bool) { focused.Set(on) })
			wireChanged(root, typed, func() {
				if n, err := strconv.Atoi(text.Get()); err == nil && n >= o.Min && n <= o.Max {
					*value = n
				}
				// 落定之后立即记账：宿主在 OnChange 里推整页的 key 的话，重装的效果就排
				// 在本回调返场之后，晚一步这一格的草稿就随旧树一起没了。
				keep.note()
			})
			increase := ui.ButtonBase()
			increase.Label("Increase " + label)
			increase.Style(s.Padding(theme.ControlPadY(), t.Space(1)), s.TextColor(s.Palette.TextMuted))
			kit.Press(increase).Children(func() { ui.Text("+") })
			// 箭头也是字段的方向键：QuantityInput 走同一份接线。只听点击的件在表单里
			// 用键盘调不了数，而 step 不只有 1，方向键得按 step 走而不是走一格。
			wireStepper(field, decrease, increase, func(dir int) {
				push(min(o.Max, max(o.Min, *value+dir*o.Step)))
			})
		})
		// What was typed is dropped when 字段 loses the focus without the。
		// 说明：text being a number, so the read-out shows the value it holds again。
		ui.Watch(focused.Get, func(on, was bool) {
			if !on && was {
				text.Set(strconv.Itoa(*value))
				keep.note()
			}
		})
		field.Style(s.Width(s.Fill))
		field.Style(s.BorderWidth(1), s.BorderColor(func() s.Color {
			if o.Error != "" {
				return s.Palette.Danger
			}
			if focused.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}))
		if o.Error != "" {
			kit.Arrive(ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		} else if o.Help != "" {
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
