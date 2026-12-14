package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextInputOptions 调整 TextInput。
type TextInputOptions struct {
	// Placeholder 是what an empty field shows；caller copy。
	Placeholder string
	// LeadingIcon 是kebab icon name painted inside the field. It is。
	// decoration, so give 字段 its accessible name with Label。
	LeadingIcon string
	// ReadOnly 保持the text selectable and copyable but out of reach。
	ReadOnly bool
	// Password 掩码the text, as a credential field does。
	Password bool
}

// TextInput 是bordered input with nothing wrapped around it. It hands back。
// 说明：the node that takes the typing, so what an app gives it - Label,。
// OnSubmit, and the Options Placeholder and 密码 - 落定 where。
// 说明：those work. TextField wraps its input in a labelled column, which。
// loses them. Key the parent container rather than 字段, as the。
// interaction colours settle while 字段 is built。
//
// 说明：The face takes the same vertical padding as a button and a drop-down, so the。
// 说明：three come out of a toolbar row the same height. components keeps that as a。
// 说明：test, since the number itself is a line box plus Space(1.5) plus the border's。
// 说明：DIP and no token spells it out。
//
// Usage:
//
//	字段 := input.TextInput(&a.宿主, input.TextInputOptions{LeadingIcon: "globe"})。
//	字段.Label("宿主")。
//	字段.OnSubmit(a.connect)。
//
// LeadingIcon 是decoration only, so the chained Label is the name a reader gets。
func TextInput(value *string, o TextInputOptions) *ui.TextInputElement {
	c := ui.Current()
	if value == nil {
		panic("input: TextInput needs a value")
	}
	t := ui.Untrack(c.Theme)
	sig_value := ptrString(value)
	in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder)
	// 宿主的 OnChange 要读到刚敲的字，所以这一条落在它前面（见 flushPtr）。
	flushPtr(in.Element, value, sig_value)
	if o.Password {
		in.Password(true)
	}
	// 同上（text_area.go）：要参与 Mix 的底色必须从主题读，palette 引用会被当黑色混合。
	background, border := t.Background, t.Border
	if o.ReadOnly {
		// 说明：A field you cannot type in stays quiet: no accent, no hover lift。
		background = background.Mix(t.Text, 0.04)
	} else {
		// Focus and hover are style attributes in 1.0: 视图只跑一趟, and the
		// look still 跟随 the 指针 and the 插入符。
		in.Style(
			s.Hover(s.BorderColor(t.Border.Mix(t.Text, 0.25))),
			s.Focused(s.BorderColor(s.Palette.Accent)),
		)
	}
	left, right := t.Space(3), t.Space(3)
	if o.LeadingIcon != "" {
		// Painted over rather than set beside the text: 字段 has to stay one。
		// node for its 内边距, 插入符 and 边框 to line up。
		left = t.Space(3) + 16 + t.Space(2)
		glyph := icon.Must(o.LeadingIcon)
		in.DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			size := t.Space(4)
			p.Icon(glyph, ui.Rect{X: r.X + t.Space(3), Y: r.Y + (r.H-size)/2, W: size, H: size}, s.Palette.TextMuted)
		}))
	}
	in.ReadOnly(o.ReadOnly).Style(s.Padding(theme.ControlPadY(), right, theme.ControlPadY(), left)).Style(s.Radius(t.Radius)).Style(s.Background(background)).Style(s.BorderWidth(1), s.BorderColor(border)).Style(ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	if o.ReadOnly {
		in.Style(s.TextColor(s.Palette.TextMuted))
	}
	return in
}
