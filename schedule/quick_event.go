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
	empty := strings.TrimSpace(*title) == ""
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		field.Children(func() {
			glyph("calendar-plus", 16).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(title).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
					return false
				}
				*pending = true
				return true
			})
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			field.BorderColor(field.AnimateColor("line", t.Border.Mix(t.Accent, unit(in.Focused())), ui.Snappy))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				*created = false
				root.SetChanged()
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("create")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			create = kit.Press(ui.ButtonBase().Label(o.Create).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText)).Disabled(empty))
			create.Background(create.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(create.Hovered())), ui.Snappy))
			create.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					glyph("plus", 14)
					ui.Text(o.Create).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
		c.Key(*created)
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted))
		if *created {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			line.TextColor(s.Palette.Success)
		}
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(line, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			name, text := "corner-down-left", o.Hint
			if *created {
				name, text = "circle-check", o.Added
			}
			glyph(name, 12)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
	})
	if *pending || create.Clicked() {
		*pending = false
		*created = true
		create.SetChanged()
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("QuickEvent", "created", "runes", utf8.RuneCountInString(*title))
	}
	return root, create
}
