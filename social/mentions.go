package social

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MentionsOptions word the editor and the empty suggestion list.
type MentionsOptions struct{ Placeholder, Empty string }

// Mentions suggests people after @ while typing; cue Select.
func Mentions(text *string, users []User, selected *string, o MentionsOptions) ui.Element {
	c := ui.Current()
	if text == nil || len(users) == 0 || selected == nil {
		panic("social: Mentions needs text, users, and selection")
	}
	ids := make([]string, len(users))
	for i, user := range users {
		validUser("Mentions", user)
		if strings.TrimPrefix(user.Handle, "@") == "" {
			panic(fmt.Sprintf("social: Mentions user %q needs a handle", user.Name))
		}
		ids[i] = user.ID
	}
	unique("Mentions", ids)
	def(&o.Placeholder, "Write with @mentions")
	def(&o.Empty, "No one matches")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pendingCaret := ui.Local(root, "pendingCaret", func() int { return -1 })
	// The caret outlives focus, which a suggestion click takes.
	lastCaret := ui.Local(root, "lastCaret", func() int { return -1 })
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		field.Border(1, field.AnimateColor("ring", t.Border.Mix(t.Accent, unit(field.FocusWithin())), ui.Snappy))
		var in ui.Element
		field.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in = ui.TextAreaBase(text).Placeholder(o.Placeholder).Lines(2, 4).Label(o.Placeholder).Style(s.Width(s.Fill), s.FontSize(t.Rem(0.9)))
			if *pendingCaret >= 0 {
				in.Focus().SetTextSelection(*pendingCaret, *pendingCaret)
				*pendingCaret = -1
			}
			if in.Changed() {
				root.SetChanged()
			}
		})
		// The token runs from the last @ to the caret.
		runes := []rune(*text)
		if in.Focused() {
			_, *lastCaret = in.TextSelection()
		}
		caret := len(runes)
		if *lastCaret >= 0 {
			caret = min(*lastCaret, len(runes))
		}
		before, after := string(runes[:caret]), string(runes[caret:])
		at := strings.LastIndex(before, "@")
		if at < 0 {
			return
		}
		query := before[at+1:]
		if strings.ContainsAny(query, " \t\n") {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("suggestions")
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: s.Palette.
			Text.Alpha(0.12)}))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Y: -t.Space(1)}, 0).Children(func() {
			shown := 0
			for _, user := range users {
				handle := strings.TrimPrefix(user.Handle, "@")
				if !strings.HasPrefix(strings.ToLower(handle), strings.ToLower(query)) {
					continue
				}
				c.Key(user.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(user.Handle).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				kit.Stagger(panel, b, shown).Children(func() {
					avatar(user, t.Space(8))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						lo, hi := kit.IndexFold(handle, query)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Spans(kit.Marked(t, "@"+handle, lo+1, hi+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
				})
				shown++
				// TODO(mygo 1.0): this handler changes *text, *pendingCaret, *lastCaret, *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					head := before[:at] + "@" + handle + " "
					*text = head + strings.TrimLeft(after, " ")
					*pendingCaret = utf8.RuneCountInString(head)
					*lastCaret = *pendingCaret
					*selected = user.ID
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Mentions", "selected")
				})
			}
			if shown == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("at-sign", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
