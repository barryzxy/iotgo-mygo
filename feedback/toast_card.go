package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastCardOptions tune a ToastCard.
type ToastCardOptions struct {
	// Action labels an optional action button.
	Action string
	// Close names the close button; "Close" when empty.
	Close string
}

// toastFace styles a toast card's surface.
func toastFace(e ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return e.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Start)).Style(s.Gap(t.Space(3))).Style(s.Width(t.Space(90))).Style(s.Padding(theme.InsetCard.Pad())).Style(s.Radius(t.Radius+2)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}))
}

// toastBody is a toast's icon, title and description.
func toastBody(tone Tone, title, body string) {
	c := ui.Current()
	t := c.Theme()
	col, glyph := look(t, tone)
	// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(col), s.Margin(t.Space(0.5), 0, 0, 0))
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold))
		if body != "" {
			kit.Muted(body)
		}
	})
}

// ToastCard is one toast: icon, title, body, action and close.
func ToastCard(tone Tone, title, body string, o ToastCardOptions) (root, act, dismiss ui.Element) {
	c := ui.Current()
	if title == "" {
		panic("feedback: ToastCard needs a title")
	}
	if o.Close == "" {
		o.Close = "Close"
	}
	t := c.Theme()
	root = toastFace(ui.Row()).Role(ui.RoleStatus).Label(title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{X: t.Space(6)}, 0)
	root.Children(func() {
		toastBody(tone, title, body)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			dismiss = closer(o.Close)
			kit.Click(dismiss, sound.Close, func() {
				kit.Log("ToastCard", "closed")
			})
			if o.Action != "" {
				act = button(o.Action, false)
				kit.Click(act, sound.Tap, func() {
					kit.Log("ToastCard", "action")
				})
			}
		})
	})
	return root, act, dismiss
}
