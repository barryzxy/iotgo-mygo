package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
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
}

// TextInput is a bordered input with nothing wrapped around it. The element it
// returns is the node that takes the typing, so the methods an app chains -
// Label, Placeholder, Password, Changed and Submitted - land where they work.
// TextField wraps its input in a labelled column, which loses them. Key the
// parent container rather than the field, as the interaction colours settle
// while the field is built.
//
// The face takes the same vertical padding as a button and a drop-down, so the
// three come out of a toolbar row the same height. components keeps that as a
// test, since the number itself is a line box plus Space(1.5) plus the border's
// DIP and no token spells it out.
//
// Usage:
//
//	field := input.TextInput(c, &a.host, input.TextInputOptions{LeadingIcon: "globe"}).Label("Host")
//	if field.Submitted() {
//		a.connect()
//	}
//
// LeadingIcon is decoration only, so the chained Label is the name a reader gets.
func TextInput(c *ui.Context, value *string, o TextInputOptions) ui.Element {
	if value == nil {
		panic("input: TextInput needs a value")
	}
	t := c.Theme()
	in := ui.TextInputBase(c, value).Placeholder(o.Placeholder)
	background, border := t.Background, t.Border
	if o.ReadOnly {
		// A field you cannot type in stays quiet: no accent, no hover lift.
		background = background.Mix(t.Text, 0.04)
	} else if !in.IsDisabled() {
		switch {
		case in.Focused():
			border = t.Accent
		case in.Hovered():
			border = t.Border.Mix(t.Text, 0.25)
		}
	}
	left, right := t.Space(3), t.Space(3)
	if o.LeadingIcon != "" {
		// Painted over rather than set beside the text: the field has to stay one
		// node for its padding, caret and border to line up.
		left = t.Space(3) + 16 + t.Space(2)
		glyph := icon.Must(o.LeadingIcon)
		in.DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			size := t.Space(4)
			p.Icon(glyph, ui.Rect{X: r.X + t.Space(3), Y: r.Y + (r.H-size)/2, W: size, H: size}, t.TextMuted)
		}))
	}
	in.ReadOnly(o.ReadOnly).Padding(theme.ControlPadY(c), right, theme.ControlPadY(c), left).
		Radius(t.Radius).Background(background).Border(1, in.AnimateColor("border", border, ui.Snappy))
	if o.ReadOnly {
		in.TextColor(t.TextMuted)
	}
	return in
}
