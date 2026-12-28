package input

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorFieldOptions 调整 ColorField。
type ColorFieldOptions struct {
	// Placeholder 是色号框空着时显出来的字，由调用方给。
	Placeholder string
	// Hex 是色号框的无障碍名；留空按 "Hex"，与原生取色面板里那一格同名。
	Hex string
	// NoLabel 不画字段上方那一行名字：label 仍是色块的无障碍名，只是不再占一行。
	NoLabel bool
	// NoHex 收掉色号框，只留那颗取色色块。存反一格是故意的：色号框默认开着，
	// 而零值必须正好是「要看见它」那一个答案。
	NoHex bool
	// Swatches 是一行常用色：点一下就取走它，色号本身就是这颗色的无障碍名。
	Swatches []s.Color
}

// ColorField 把一颗取色色块、一格可写的色号与一行常用色拼成颜色字段，值住宿主的 *color。
//
// 色块直接用 MyGo 原生的 ui.ColorWell：它自己就是一颗点了会浮出取色面板的色样，
// 键盘、无障碍（RoleColorWell，读出色号）与「点外面收起来」都在它身上，本包再画
// 一颗就是第二份要维护的取色器。它把用户的选择经 OnChange 报上来，这一件于是在
// 那里推宿主、出声音——面板是原生画的，本件插不进它的点击。
//
// 不自己起浮层也不抄 color 包里那现成的一份是因为分层：本包 tier 3，而 overlay 与
// color 都在 tier 4——向上伸手是 archtest 判红的，那一行常用色于是也是就地画的。
//
// 色号框只认 #rgb/#rgba/#rrggbb/#rrggbbaa（走 style.ParseHex 这一份解析），读不懂
// 就把边框转 Danger 而不写值——按 IntegerField 那一档口径，红边就是说给用户听的话，
// 不再另挂一行说明。删空不报，失焦则把读不懂的那一串换成字段真正的色号（同 PortField）。
//
// Usage:
//
//	field := input.ColorField("Tint", &a.tint, input.ColorFieldOptions{Swatches: brand})
//	field.OnChange(a.repaint)
func ColorField(label string, color *s.Color, o ColorFieldOptions) ui.Element {
	c := ui.Current()
	if label == "" || color == nil {
		panic("input: ColorField needs a label and a color")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Choose a color"
	}
	if o.Hex == "" {
		o.Hex = "Hex"
	}
	t := ui.Untrack(c.Theme)
	// 色块要的是信号，值却住在宿主指针里：接过去的是 TextInput 用的同一座桥（见 ptrValue），
	// 于是宿主从别处换色、面板里选色、框里敲色号，三面读写的都是同一个数。
	col := ptrValue[s.Color](color, "color")
	// 框里的字可以与字段长得不一样（敲了一半、敲错了），所以这一格走 keepDraft 的草稿。
	keep := keepDraft(color, func() string { return hexOf(*color) })
	text := keep.text
	bad := ui.NewSignal(false)
	focused := ui.NewSignal(false)
	// self 认「刚这一笔是色号框自己敲进去的」：只有那种情况不该把刚打的字改成规范色号，
	// 面板与常用色选中的色则要照旧写回框里。
	self := false
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// land 落一个用户选定的色：写信号（镜像自会把指针跟上）、刷完这一轮、再报宿主改过。
	// 先 Flush 是让宿主的 OnChange 读得到新指针（见 flushPtr）。
	land := func(got s.Color, typed bool) {
		if got == col.Peek() {
			return
		}
		self = typed
		col.Set(got)
		ui.Flush()
		root.SetChanged()
		kit.Log("ColorField", "changed", "hex", hexOf(got), "label", label)
	}
	// 别处换了色就跟着改框里那几个字。不在这里推 SetChanged：声音与「改过」属于动作，
	// 原生面板那一下已经由它自己的 OnChange 报过，宿主从外头写的则不算用户改的。
	kit.WhenMoved(col.Get, func(now, _ s.Color) {
		if self {
			self = false
			return
		}
		text.Set(hexOf(now))
		bad.Set(false)
		keep.note()
	})
	return root.Children(func() {
		if !o.NoLabel {
			ui.Text(label).Style(s.FontWeight(500))
		}
		row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
		row.Children(func() {
			// 色块不包 kit.Click：1.0 的 OnClick 是覆盖而不是追加，包上去就把它自己那条
			// 「点了浮出面板」顶掉了。要接的层是 OnChange，原生面板正是从那里报上来的。
			well := ui.ColorWell(col).Label(label).Style(s.NoShrink(true))
			kit.Change(well, sound.Select, func() {
				root.SetChanged()
				kit.Log("ColorField", "picked", "hex", hexOf(col.Peek()), "label", label)
			})
			if !o.NoHex {
				in := ui.TextInputBase(text).Placeholder(o.Placeholder).Label(o.Hex)
				// 失焦而框里的字又不是字段那一刻的色号时，那几个字就丢弃，让读数重显它真正持有的值
				// （同 IntegerField）：读不懂的那一串只红过框边，从来就没落回过颜色。
				in.OnFocus(func(on bool) {
					focused.Set(on)
					if on {
						return
					}
					text.Set(hexOf(col.Peek()))
					bad.Set(false)
					keep.note()
				})
				in.OnChange(func() {
					// 读草稿用 Peek：这里要的就是此刻框里那几个字（见 keepDraft）。
					raw := text.Peek()
					if raw == "" {
						bad.Set(false)
						return
					}
					got, err := s.ParseHex(raw)
					bad.Set(err != nil)
					if err != nil {
						return
					}
					land(got, true)
					// 落定之后立即记账，晚一步这一格的草稿就随旧树一起没了（见 IntegerField）。
					keep.note()
				})
				in.Style(s.Width(t.Space(16)), s.MinWidth(0), s.NoShrink(true),
					s.Padding(theme.ControlPadY(), t.Space(2)), s.Radius(t.Radius), s.Background(t.Background),
					s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
						// 先把两根信号都读掉再分支：只读命中的那一根，另一根就订不上（见 shortcut_input）。
						isBad, on := bad.Get(), focused.Get()
						switch {
						case isBad:
							return s.Palette.Danger
						case on:
							return s.Palette.Accent
						}
						return s.Palette.Border
					}, ui.Snappy).Get),
				)
			}
			for i, sw := range o.Swatches {
				cell := kit.Press(ui.ButtonBase().Key(i).Label(hexOf(sw)).Tooltip(hexOf(sw)).Style(
					s.Width(t.Space(5)), s.Height(t.Space(5)), s.NoShrink(true),
					s.Background(sw), s.Radius(t.Radius), s.BorderWidth(1),
					s.BorderColor(ui.AnimateColorTo(func() s.Color {
						if col.Get() == sw {
							return s.Palette.Accent
						}
						return s.Palette.Border
					}, ui.Snappy).Get),
				))
				cell.Checked(func() bool { return col.Get() == sw })
				kit.Click(cell, sound.Select, func() { land(sw, false) })
			}
		})
	})
}

// hexOf 把颜色写成色号：不透明时六位，带透明度就八位。与 color 包的同一份写法，
// 但本包不向上够 tier 4，一个 fmt.Sprintf 的事不值得为它开一条依赖。
func hexOf(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}
