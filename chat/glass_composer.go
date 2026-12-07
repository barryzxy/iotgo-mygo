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
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
	blank := strings.TrimSpace(*draft) == ""
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() string { return "" })
	var stop, send ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(2), 0), s.Radius(t.Radius*2), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.04)})).
			Material(glass.Glass{Style: glass.Regular, Tint: s.Palette.Surface.Alpha(.6)}).Children(func() {
			// TODO(mygo 1.0): .MinHeight(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextAreaBase(draft).Lines(1, o.Lines).
				Placeholder(o.Placeholder).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || k.Mods != 0 {
						return false
					}
					if text := strings.TrimSpace(k.Text()); text != "" {
						*pending = text
						k.SetText("")
					}
					return true
				}).Style(s.Width(s.Fill), s.MinHeight(t.Space(10)), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent), s.Padding(0, t.Space(3))).Label(o.Label)

			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			in.OnChange(func() {
				root.SetChanged()
			})
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(t.Space(2), 0, 0, 0), s.Padding(0, t.Space(3)), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					if o.Accessory != nil {
						o.Accessory()
					}
				})
				if o.Running && blank {
					stop = pill(o.Stop, "square", s.Palette.Danger, s.Palette.Danger, false)
				}
				if !o.Running || !blank {
					send = pill(o.Send, "send", s.Palette.Accent, s.Palette.AccentText, blank)
				}
			})
		})
		if l == nil {
			return
		}
		l.footerHeight = 0
		if o.Footer != nil {
			l.footerHeight = footerRow
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("composer-footer").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(1), t.Space(3), 0, t.Space(3))).
				Children(func() { o.Footer() })
		}
		// Only a resting card shows the height the blur is measured against.
		if blank {
			card.Draw(func(_ *ui.Painter, r ui.Rect) {
				if l.cardHeight != r.H {
					l.cardHeight = r.H
					// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
					c.Invalidate()
				}
			})
		}
	})
	stop.OnClick(func() {
		o.OnStop()
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("GlassComposer", "stopped")
	})
	send.OnClick(func() {
		*pending = strings.TrimSpace(*draft)
		*draft = ""
		root.SetChanged()
	})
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
func pill(label, glyph string, back, fore s.Color, disabled bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).
		Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(disabled)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Style(s.Background(back)).Style(s.TextColor(fore)).Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	return b
}
