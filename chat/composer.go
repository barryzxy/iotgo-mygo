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
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	// 文本域写的是信号，草稿靠宿主镜像跟进：输入框改了，外面的 *draft 也跟着变。
	draftSig := host(draft)
	submit := func(text string) {
		if text == "" {
			return
		}
		onSend(text)
		sound.Play(sound.Send)
		kit.Log("Composer", "sent", "runes", utf8.RuneCountInString(text))
	}
	root.Children(func() {
		attach = round(o.Attach, "paperclip")
		ui.TextAreaBase(draftSig).Lines(1, 6).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 {
				return false
			}
			// 回车就把这一行发出去：清空输入框，再交给外面。
			text := strings.TrimSpace(k.Text())
			if text == "" {
				return true
			}
			k.SetText("")
			submit(text)
			return true
		}).Style(s.Grow(1), s.Padding(t.Space(1.5), 0)).Label(o.Placeholder)
		send = kit.Press(ui.ButtonBase().Label(o.Send).Tooltip(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).
			Disabled(func() bool { return strings.TrimSpace(draftSig.Get()) == "" })
		sHot := wireHover(send)
		send.Style(s.Background(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(sHot.Get())) })).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Icon(icon.Must("send")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	})
	kit.Click(attach, sound.Tap, func() {
		kit.Log("Composer", "attach")
	})
	send.OnClick(func() {
		text := strings.TrimSpace(draftSig.Peek())
		draftSig.Set("")
		submit(text)
	})
	return root, send, attach
}
