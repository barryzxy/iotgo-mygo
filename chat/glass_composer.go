package chat

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GlassComposerOptions tune a GlassComposer. Enter sends outside input-method
// composition; Shift+Enter adds a newline. While Running, Stop is shown, and a
// draft still offers Send so a host can interrupt its run with the new turn.
type GlassComposerOptions struct {
	// Label names the editor, Placeholder hints while it is empty.
	Label, Placeholder string
	// Send and Stop name the two pill actions.
	Send, Stop string
	// Running reports the host is still working.
	Running bool
	// Accessory holds controls in the card's bottom row, such as chips.
	Accessory func()
	// Footer sits under the card, so the glass stays visually light.
	Footer func()
	// OnStop runs when Stop is clicked. Required while Running.
	OnStop func()
	// Lines caps how tall the editor grows; zero gives six lines.
	Lines int
}

// GlassComposer keeps the draft, the actions and Enter, and swaps only the
// surface for glass. l may be nil outside a floating conversation; with one,
// the conversation's blur reaches the middle of the card at rest.
func GlassComposer(l *FloatingConversationState, draft *string, onSend func(text string), o GlassComposerOptions) ui.Element {
	c := ui.Current()
	if draft == nil || onSend == nil {
		panic("chat: GlassComposer needs a draft and a send func")
	}
	if o.Running && o.OnStop == nil {
		panic("chat: GlassComposer running needs a stop func")
	}
	def(&o.Label, "Message")
	def(&o.Placeholder, "Message")
	def(&o.Send, "Send")
	def(&o.Stop, "Stop")
	if o.Lines < 0 {
		panic("chat: GlassComposer lines must not be negative")
	}
	if o.Lines == 0 {
		o.Lines = 6
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
	// 文本域写的是信号，草稿靠宿主镜像跟进；按钮的存留与禁用都读它。
	draftSig := host(draft)
	blank := func() bool { return strings.TrimSpace(draftSig.Get()) == "" }
	submit := func(text string) {
		if text == "" {
			return
		}
		onSend(text)
		sound.Play(sound.Send)
		kit.Log("GlassComposer", "sent", "runes", utf8.RuneCountInString(text))
	}
	// 两颗动作各自带好自己的回调再交出去：Show 是懒建的，露出来时才装配，
	// 回调要是挂在外面，重装配出来的那一颗就是只会画不会按的空壳。
	stopPill := func() ui.Element {
		b := pill(o.Stop, "square", s.Palette.Danger, s.Palette.Danger, func() bool { return false })
		b.OnClick(func() {
			o.OnStop()
			sound.Play(sound.Tap)
			kit.Log("GlassComposer", "stopped")
		})
		return b
	}
	sendPill := func() ui.Element {
		b := pill(o.Send, "send", s.Palette.Accent, s.Palette.AccentText, blank)
		b.OnClick(func() {
			text := strings.TrimSpace(draftSig.Peek())
			draftSig.Set("")
			submit(text)
		})
		return b
	}
	root.Children(func() {
		card := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(2), 0), s.Radius(t.Radius*2), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.04)})).
			Material(glass.Glass{Style: glass.Regular, Tint: s.Palette.Surface.Alpha(.6)}).Children(func() {
			ui.TextAreaBase(draftSig).Lines(1, o.Lines).
				Placeholder(o.Placeholder).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || k.Mods != 0 {
						return false
					}
					// 回车把这一行发出去：清空输入框，再交给外面。
					text := strings.TrimSpace(k.Text())
					if text == "" {
						return true
					}
					k.SetText("")
					submit(text)
					return true
				}).Style(s.Width(s.Fill), s.MinHeight(t.Space(10)), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent), s.Padding(0, t.Space(3))).Label(o.Label)

			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(t.Space(2), 0, 0, 0), s.Padding(0, t.Space(3)), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					if o.Accessory != nil {
						o.Accessory()
					}
				})
				// 两个动作谁在场、Send 禁不禁用，都随草稿变。
				ui.Show(func() bool { return o.Running && blank() }, func() {
					stopPill()
				})
				ui.Show(func() bool { return !o.Running || !blank() }, func() {
					sendPill()
				})
			})
		})
		if l == nil {
			return
		}
		l.footerHeight = 0
		if o.Footer != nil {
			l.footerHeight = footerRow
			ui.Row().Key("composer-footer").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(1), t.Space(3), 0, t.Space(3))).
				Children(o.Footer)
		}
		// Only a resting card shows the height the blur is measured against.
		// 量高是装配那一轮的事：读一次就够，按钮的显隐才跟着草稿走（上面那两条 Show）。
		if ui.Untrack(blank) {
			card.Draw(func(_ *ui.Painter, r ui.Rect) {
				if l.cardHeight != r.H {
					l.cardHeight = r.H
				}
			})
		}
	})
	return root
}

// pill is a filled round action; disabled ones ignore clicks.
func pill(label, glyph string, back, fore s.Color, disabled func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).
		Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(disabled)
	b.Style(s.Background(back)).Style(s.TextColor(fore)).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	return b
}
