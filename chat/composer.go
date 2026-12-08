package chat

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

// ComposerOptions tune a Composer.
type ComposerOptions struct {
	Placeholder, Attach, Send string
}

// Composer has attach, a text area and send; Enter sends.
func Composer(draft *string, onSend func(text string), o ComposerOptions) (root, send, attach ui.Element) {
	c := ui.Current()
	if draft == nil || onSend == nil {
		panic("chat: Composer needs a draft and a send func")
	}
	def(&o.Placeholder, "Message")
	def(&o.Attach, "Attach")
	def(&o.Send, "Send")
	t := c.Theme()
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	pending := ui.NewSignal[string]("")
	blank := strings.TrimSpace(*draft) == ""
	root.Children(func() {
		attach = round(o.Attach, "paperclip")
		in := ui.TextAreaBase(draft).Lines(1, 6).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 {
				return false
			}
			if text := strings.TrimSpace(k.Text()); text != "" {
				pending.Set(text)
				k.SetText("")
			}
			return true
		}).Style(s.Grow(1), s.Padding(t.Space(1.5), 0)).Label(o.Placeholder)

		in.OnChange(func() {
			root.SetChanged()
		})
		send = kit.Press(ui.ButtonBase().Label(o.Send).Tooltip(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).
			Disabled(blank)
		send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(send.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Icon(icon.Must("send")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	})
	kit.Click(attach, sound.Tap, func() {
		kit.Log("Composer", "attach")
	})
	text := pending.Peek()
	pending.Set("")
	if text == "" && !blank && send.Clicked() {
		text = strings.TrimSpace(*draft)
		*draft = ""
	}
	if text != "" {
		onSend(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("Composer", "sent", "runes", utf8.RuneCountInString(text))
	}
	return root, send, attach
}
