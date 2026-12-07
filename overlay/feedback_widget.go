package overlay

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FeedbackWidgetOptions tune a FeedbackWidget.
type FeedbackWidgetOptions struct {
	Label, Title, Placeholder, Send string
}

// FeedbackWidget is a round button opening a form.
func FeedbackWidget(text *string, open *bool, o FeedbackWidgetOptions) (root, send ui.Element) {
	c := ui.Current()
	if text == nil || open == nil {
		panic("overlay: FeedbackWidget needs text and open")
	}
	def(&o.Label, "Feedback")
	def(&o.Title, "Send feedback")
	def(&o.Placeholder, "What can we improve?")
	def(&o.Send, "Send")
	t := c.Theme()
	root = ui.Box().Style(s.AlignSelf(s.End))
	field := opening(root, *open)
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.2)}))).Expanded(*open)
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentText, 0.12*unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
			Children(func() {
				glyph := "message-square"
				if *open {
					glyph = "x"
				}
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Style(s.Margin(0, 0, t.Space(2), 0)).Style(s.Width(t.Space(80))).Style(s.Padding(theme.InsetCard.Pad())).Style(s.Gap(t.Space(3))).Style(s.Radius(t.Radius*1.5)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)})).Style(s.Origin(1, 1))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.92}, 0)
			ui.Text(o.Title).Style(s.FontWeight(s.Bold))
			// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
			area := ui.TextArea(text).Placeholder(o.Placeholder).Lines(3, 8).Label(o.Title).Style(s.Width(s.Fill)).Bind(field)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			area.OnChange(func() {
				root.SetChanged()
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				send = primary(o.Send, s.Palette.Accent, s.Palette.AccentText).Disabled(strings.TrimSpace(*text) == "")
				send.OnClick(func() {
					*open = false
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("FeedbackWidget", "sent", "length", len(*text))
				})
			})
		}).Dismissed() {
			root.SetChanged()
		}
	})
	if opened, _ := moved(root, *open, "FeedbackWidget"); opened {
		sound.Play(sound.Open)
	}
	return root, send
}
