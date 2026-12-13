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
	// OutOfRange 是「框里的数不在 Min..Max 之内」那一行的说法，调用方文案；留空则由件按 Min 与 Max 拼一句，形状与 PortField 那句相同。
	// 越界只把框边与这一行染成 Danger，不动值：件先通知宿主、后把文本写回指针那一套不变，
	// 但人得看得见是哪一位多打了，否则看上去就是敲不进去。
	OutOfRange string
	// NoRangeWarn 连越界那句默认话也不拼：格子只染框边，底下不多长一行。
	// 与别的控件排在同一条脸高上的件（配合 NoLabel）长第二行就会把整条撑高，那一格本来也没地方摆一句说明。
	NoRangeWarn bool
}

// IntegerField 输入a whole number and nudges it by step。
//
// label 是调用方文案：它命名框与两颗箭头，并且（除非 NoLabel）画在框上方。
//
// 框里还没落回字段的那几个字（删空的、越界的）在这一件被重装配时留着：宿主把整页包
// 在 DynamicOn 里、每敲一键推一次 key 是常见写法，件假设了「重装即重置」的话，那个人人
// 都会做的「全删了重打」就变成了「删不动」。
//
// 越界的那几个字要说话：光把它们留在框里、值一动不动，人的读法是「这个数不让设」，
// 而实情是它超出了区间。所以框边与下面那一行跟着框里的字变，失焦回读旧值之前先把原因摆出来。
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
	// 越界的说法在这里定死：留空由件拼一句，NoRangeWarn 则是根本不要那一行。
	// 底下只问「有没有这句话」，不必在框边与那一行两处重复判断。
	if o.OutOfRange == "" && !o.NoRangeWarn {
		o.OutOfRange = "Use a number from " + strconv.Itoa(o.Min) + " through " + strconv.Itoa(o.Max) + "."
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// 不是 ui.NewSignal：那一格的新信号只认字段当时的值，跨不过宿主的那一轮重装（见 keepDraft）。
	keep := keepDraft(value, func() string { return strconv.Itoa(*value) })
	text := keep.text
	focused := ui.NewSignal[bool](false)
	// over 读的是框里那几个字，不是字段：越界的草稿本来就不落回字段（见 wireChanged），
	// 只有框能说明哪一位多打了。删空不报：刚点进来就吃一句红字没人看得懂（PortField 同口径）。
	over := func() bool {
		if text.Get() == "" {
			return false
		}
		n, err := strconv.Atoi(text.Get())
		return err != nil || n < o.Min || n > o.Max
	}
	// red 是「这一格现在得变红」：调用方给的错优先，其次才是越界。染框边不占高度，
	// 所以 NoRangeWarn 管不着它——挤成一排的格子至少还红得起来。
	red := func() bool { return o.Error != "" || over() }
	// bottom 是「底下那一行归谁」：调用方的错永远在，越界的说法在被压掉时让位，都没有才是 Help。
	bottom := func() bool { return o.Error != "" || (o.OutOfRange != "" && over()) }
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
			if red() {
				return s.Palette.Danger
			}
			if focused.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}))
		// 底下那一行随框里的字变，所以是分支而不是装配期定死的一次判断（PortField 同一份
		// 写法）：调用方的错永远在，越界的说法只在多打那几位时冒出来，都没有才是 Help。
		ui.Show(bottom, func() {
			line := o.OutOfRange
			if o.Error != "" {
				line = o.Error
			}
			kit.Arrive(ui.Text(line).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85))), s.Transform{}, 0)
		})
		ui.Show(func() bool { return !bottom() && o.Help != "" }, func() {
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		})
	})
}
