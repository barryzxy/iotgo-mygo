package agent

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PromptBoxOptions tune a PromptBox.
type PromptBoxOptions struct {
	Placeholder, Attach, Send, Hint string
}

// PromptBox is a large prompt input with model and attach.
func PromptBox(draft *string, model string, onSend func(text string), o PromptBoxOptions) (root, send, attach ui.Element) {
	c := ui.Current()
	if draft == nil || model == "" || onSend == nil {
		panic("agent: PromptBox needs a draft, a model and a send func")
	}
	def(&o.Placeholder, "Ask anything")
	def(&o.Attach, "Attach")
	def(&o.Send, "Send")
	def(&o.Hint, "Enter to send · Shift+Enter for a new line")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(root.FocusWithin())) }, ui.Snappy).Get))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.NewSignal[string]("")
	draftSig := ui.NewSignal(*draft)
	ui.Watch(draftSig.Get, func(_, _ string) { *draft = draftSig.Get() })
	root.Children(func() {
		in := ui.TextArea(draftSig).Lines(2, 8).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 {
				return false
			}
			text := strings.TrimSpace(k.Text())
			if text == "" {
				return true
			}
			k.SetText("")
			draftSig.Set("")
			*draft = ""
			onSend(text)
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("PromptBox", "sent", "runes", utf8.RuneCountInString(text))
			return true
		}).Style(s.Width(s.Fill)).Label(o.Placeholder)

		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		in.OnChange(func() {
			root.SetChanged()
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.DynamicOn(draftSig.Get, func(string) {
			blank := strings.TrimSpace(draftSig.Get()) == ""
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				attach = round(o.Attach, "paperclip")
				kit.Click(attach, sound.Tap, func() {
					kit.Log("PromptBox", "attach")
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface)).
					Children(func() {
						ui.Icon(icon.Must("sparkles")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(model).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				send = kit.Press(ui.ButtonBase().Label(o.Send).Tooltip(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(blank))
				sendHot := wireHover(send)
				send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					if blank {
						return s.Palette.SurfaceHover
					}
					return t.Accent.Mix(t.AccentHover, unit(sendHot.Get()))
				}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(!blank)) }, ui.Snappy).Get)).
					Children(func() { ui.Icon(icon.Must("arrow-up")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
				send.OnClick(func() {
					if blank {
						return
					}
					text := strings.TrimSpace(draftSig.Get())
					if text == "" {
						return
					}
					draftSig.Set("")
					onSend(text)
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("PromptBox", "sent", "runes", utf8.RuneCountInString(text))
				})
			})
		})
	})
	ui.Watch(pending.Get, func(was, text string) {
		if text == "" || text == was {
			return
		}
		pending.Set("")
		onSend(text)
		*draft = ""
		draftSig.Set("")
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("PromptBox", "sent", "runes", utf8.RuneCountInString(text))
	})
	return root, send, attach
}
