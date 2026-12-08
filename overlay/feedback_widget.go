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
	// OnSend runs as the user sends, with what the field holds, before the
	// panel closes. 1.0 的 OnClick 是一个槽位，宿主再往返回的按钮上挂一个就把它
	// 顶掉，所以动作从选项进来，和 ConfirmDialog.Confirmed 一致。
	OnSend func(text string)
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
	t := ui.Untrack(c.Theme)
	root = ui.Box().Style(s.AlignSelf(s.End))
	openSig := hostOpen(root, open)
	textSig := ptrString(text)
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.2)}))).Expanded(openSig)
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentText, 0.12*unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
			Children(func() {
				// The button becomes a close affordance while the form shows,
				// so the glyph is a branch on the open state.
				glyph := func(name string) {
					ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				}
				ui.Show(openSig, func() { glyph("x") }, func() { glyph("message-square") })
			})
		b.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		ui.PopoverBase(b, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(0, 0, t.Space(2), 0)).Style(s.Width(t.Space(80))).Style(s.Padding(theme.InsetCard.Pad())).Style(s.Gap(t.Space(3))).Style(s.Radius(t.Radius*1.5)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.24)})).Style(s.Origin(1, 1))
			kit.Arrive(panel, s.Transform{Scale: 0.92}, 0)
			ui.Text(o.Title).Style(s.FontWeight(s.Bold))
			area := ui.TextAreaBase(textSig).Placeholder(o.Placeholder).Lines(3, 8).Label(o.Title).Style(s.Width(s.Fill)).AutoFocus()
			wireOpenFocus(openSig, area)
			area.OnChange(func() {
				root.SetChanged()
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				send = primary(o.Send, s.Palette.Accent, s.Palette.AccentText).Disabled(func() bool { return strings.TrimSpace(textSig.Get()) == "" })
				send.OnClick(func() {
					openSig.Set(false)
					sound.Play(sound.Send)
					kit.Log("FeedbackWidget", "sent", "length", len(textSig.Get()))
					if o.OnSend != nil {
						o.OnSend(textSig.Get())
					}
				})
			})
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "FeedbackWidget", func() { sound.Play(sound.Open) }, nil)
	return root, send
}
