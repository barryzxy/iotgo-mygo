package chat

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/plugins/glass"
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
	Accessory func(*ui.Context)
	// Footer sits under the card, so the glass stays visually light.
	Footer func(*ui.Context)
	// OnStop runs when Stop is clicked. Required while Running.
	OnStop func()
	// Lines caps how tall the editor grows; zero gives six lines.
	Lines int
}

// GlassComposer keeps the draft, the actions and Enter, and swaps only the
// surface for glass. l may be nil outside a floating conversation; with one,
// the conversation's blur reaches the middle of the card at rest.
func GlassComposer(c *ui.Context, l *FloatingConversationState, draft *string, onSend func(text string), o GlassComposerOptions) ui.Element {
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
	t := c.Theme()
	root := ui.Column(c).FillWidth().MinWidth(0).Shrink(0)
	blank := strings.TrimSpace(*draft) == ""
	pending := ui.Local(root, "pending", func() string { return "" })
	var stop, send ui.Element
	root.Children(func() {
		card := ui.Column(c).FillWidth().MinWidth(0).Padding(t.Space(2), 0).Radius(t.Radius*2).
			Border(1, t.Border).Shadow(0, 2, 8, 0, kit.Shade(0.04)).
			Material(glass.Glass{Style: glass.Regular, Tint: t.Surface.Alpha(.6)}).Children(func() {
			in := ui.TextAreaBase(c, draft).FillWidth().Lines(1, o.Lines).MinHeight(t.Space(10)).
				Placeholder(o.Placeholder).Label(o.Label).Border(0, ui.Color{}).Background(ui.Color{}).
				Padding(0, t.Space(3)).OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				if text := strings.TrimSpace(k.Text()); text != "" {
					*pending = text
					k.SetText("")
				}
				return true
			})
			if in.Changed() {
				root.SetChanged()
			}
			ui.Row(c).FillWidth().MinWidth(0).Margin(t.Space(2), 0, 0, 0).Padding(0, t.Space(3)).
				AlignItems(ui.Center).Gap(t.Space(2)).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(t.Space(1)).Children(func() {
					if o.Accessory != nil {
						o.Accessory(c)
					}
				})
				if o.Running && blank {
					stop = pill(c, o.Stop, "square", t.Danger, t.Danger, false)
				}
				if !o.Running || !blank {
					send = pill(c, o.Send, "send", t.Accent, t.AccentText, blank)
				}
			})
		})
		if l == nil {
			return
		}
		l.footerHeight = 0
		if o.Footer != nil {
			l.footerHeight = footerRow
			ui.Row(c).Key("composer-footer").FillWidth().MinWidth(0).Padding(t.Space(1), t.Space(3), 0, t.Space(3)).
				Children(func() { o.Footer(c) })
		}
		// Only a resting card shows the height the blur is measured against.
		if blank {
			card.Draw(func(_ *ui.Painter, r ui.Rect) {
				if l.cardHeight != r.H {
					l.cardHeight = r.H
					c.Invalidate()
				}
			})
		}
	})
	if stop.Clicked() {
		o.OnStop()
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("GlassComposer", "stopped")
	}
	if send.Clicked() {
		*pending = strings.TrimSpace(*draft)
		*draft = ""
		root.SetChanged()
	}
	if text := *pending; text != "" {
		*pending = ""
		onSend(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("GlassComposer", "sent", "runes", utf8.RuneCountInString(text))
	}
	return root
}

// pill is a filled round action; disabled ones ignore clicks.
func pill(c *ui.Context, label, glyph string, back, fore ui.Color, disabled bool) ui.Element {
	t := c.Theme()
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(t.Space(7), t.Space(7)).
		Shrink(0).Center().Radius(999)).Disabled(disabled)
	b.Background(back).TextColor(fore).Children(func() {
		ui.Icon(c, icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx)
	})
	return b
}
