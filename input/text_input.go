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
	// Placeholder 是空字段显出来的文案，由调用方给。
	Placeholder string
	// LeadingIcon 是画在字段内部的 kebab 图标名。它只是装饰，
	// 所以字段的名字仍要用 Label 交给辅助技术。
	LeadingIcon string
	// ReadOnly 让文本仍然可选中、可复制，但改不动。
	ReadOnly bool
	// Password 按凭证字段的样子掩码文本。
	Password bool
}

// TextInput 是带边框的输入框，外面不包任何东西。它交回的是接住敲字
// 的那个节点，所以应用给它的东西——Label、OnSubmit，
// 以及 Options 里的 Placeholder 与 Password——都落在认它们的地方。
// TextField 把输入框包在带标题的一列里，那一手会把它们丢掉。
// 打 key 要打父容器而不是字段本身，因为交互色是在
// 字段装配时就定下的。
//
// 这张脸用与按钮、下拉相同的纵向内边距，所以三者从
// 工具条那一行出来是一样高的。components 把这件事留成
// 了一条测试，因为那个数本身是一行盒子加 Space(1.5)
// 再加边框的 DIP，没有任何 token 写明它。
//
// Usage:
//
//	field := input.TextInput(&a.host, input.TextInputOptions{LeadingIcon: "globe"})
//	field.Label("Host")
//	field.OnSubmit(a.connect)
//
// LeadingIcon 只是装饰，所以链在后面的 Label 才是读屏得到的名字。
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
		// 不能输入的格子保持安静：不给强调色，也不给悬停抬起。
		background = background.Mix(t.Text, 0.04)
	} else {
		// 焦点与悬停在 1.0 里是样式属性：视图只跑一趟，而模样
		// 仍然跟着指针与插入符走。
		in.Style(
			s.Hover(s.BorderColor(t.Border.Mix(t.Text, 0.25))),
			s.Focused(s.BorderColor(s.Palette.Accent)),
		)
	}
	left, right := t.Space(3), t.Space(3)
	if o.LeadingIcon != "" {
		// 图标画在字段之上而不是摆在文字旁边：字段必须保持成一个节点，
		// 它的内边距、插入符与边框才对得齐。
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
