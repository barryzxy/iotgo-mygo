package schedule

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickEventOptions are the quick event labels.
type QuickEventOptions struct{ Placeholder, Create, Hint, Added string }

// QuickEvent enters a one-line event; cue Pop.
func QuickEvent(title *string, created *bool, o QuickEventOptions) (root, create ui.Element) {
	c := ui.Current()
	if title == nil || created == nil {
		panic("schedule: QuickEvent needs title and state")
	}
	def(&o.Placeholder, "Event title")
	def(&o.Create, "Create")
	def(&o.Hint, "Press Enter to add it to your calendar")
	def(&o.Added, "Added to calendar")
	t := c.Theme()
	// Title and created flag are mirrored: the field writes the title as it is
	// typed, the line under it reads the flag to say whether the event landed, and
	// the button reads the title to know when there is something to make.
	text, made := ptrString(title), ptrBool(created)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(3)))
	// add is the one way an event is made, so the button and the Enter
	// key agree
	// on what counts as a title and on the sound and the log line it
	// earns.
	add := func() {
		typed := strings.TrimSpace(text.Get())
		if typed == "" {
			return
		}
		made.Set(true)
		sound.Play(sound.Pop)
		kit.Log("QuickEvent", "created", "runes", utf8.RuneCountInString(typed))
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1))
		focused := ui.NewSignal(false)
		field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color {
			return t.Border.Mix(t.Accent, unit(focused.Get()))
		}, ui.Snappy).Get))
		field.Children(func() {
			glyph("calendar-plus", 16).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(text).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
			in.OnFocus(focused.Set)
			in.OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEnter {
					return false
				}
				add()
				return true
			})
			in.OnChange(func() { made.Set(false) })
			create = kit.Press(ui.ButtonBase().Label(o.Create).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText)).Disabled(func() bool { return strings.TrimSpace(text.Get()) == "" })).Key("create")
			createHovered := hover(create)
			create.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(createHovered())) }, ui.Snappy).Get))
			create.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					glyph("plus", 14)
					ui.Text(o.Create).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			create.OnClick(add)
		})
		line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ui.AnimateColorTo(func() s.Color {
			return s.Palette.TextMuted.Mix(s.Palette.Success, unit(made.Get()))
		}, ui.Snappy).Get))
		kit.Arrive(line, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			// The hint and the receipt are two faces of one line, and only one is
			// ever on screen: the branch swap is what replays the arrival, as the
			// old remount key on the row did.
			ui.Show(made, func() {
				glyph("circle-check", 12)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Added).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			}, func() {
				glyph("corner-down-left", 12)
				ui.Text(o.Hint).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	return root, create
}
