package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextInputOptions tune a TextInput.
type TextInputOptions struct {
	// Placeholder is what an empty field shows; caller copy.
	Placeholder string
	// LeadingIcon is a kebab icon name painted inside the field. It is
	// decoration, so give the field its accessible name with Label.
	LeadingIcon string
	// ReadOnly keeps the text selectable and copyable but out of reach.
	ReadOnly bool
	// Password masks the text, as a credential field does.
	Password bool
}

// TextInput is a bordered input with nothing wrapped around it. It hands back
// the node that takes the typing, so what an app gives it - Label,
// OnSubmit, and the options Placeholder and Password - lands where
// those work. TextField wraps its input in a labelled column, which
// loses them. Key the parent container rather than the field, as the
// interaction colours settle while the field is built.
//
// The face takes the same vertical padding as a button and a drop-down, so the
// three come out of a toolbar row the same height. components keeps that as a
// test, since the number itself is a line box plus Space(1.5) plus the border's
// DIP and no token spells it out.
//
// Usage:
//
//	field := input.TextInput(&a.host, input.TextInputOptions{LeadingIcon: "globe"})
//	field.Label("Host")
//	field.OnSubmit(a.connect)
//
// LeadingIcon is decoration only, so the chained Label is the name a reader gets.
func TextInput(value *string, o TextInputOptions) *ui.TextInputElement {
	c := ui.Current()
	if value == nil {
		panic("input: TextInput needs a value")
	}
	t := ui.Untrack(c.Theme)
	sig_value := ptrString(value)
	in := ui.TextInputBase(sig_value).Placeholder(o.Placeholder)
	if o.Password {
		in.Password(true)
	}
	background, border := s.Palette.Background, s.Palette.Border
	if o.ReadOnly {
		// A field you cannot type in stays quiet: no accent, no hover lift.
		background = background.Mix(t.Text, 0.04)
	} else {
		// Focus and hover are style attributes in 1.0: the view runs once, and the
		// look still follows the pointer and the caret.
		in.Style(
			s.Hover(s.BorderColor(t.Border.Mix(t.Text, 0.25))),
			s.Focused(s.BorderColor(s.Palette.Accent)),
		)
	}
	left, right := t.Space(3), t.Space(3)
	if o.LeadingIcon != "" {
		// Painted over rather than set beside the text: the field has to stay one
		// node for its padding, caret and border to line up.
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
