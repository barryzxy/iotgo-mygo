package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FindBarOptions are the strings a FindBar draws; empty fields fall back to
// the English defaults, mirroring ui.FindBar. The library does not translate,
// so a host passes T() output here and the bar reads in the window's language.
type FindBarOptions struct {
	// Placeholder is the query field's empty text (caller copy).
	Placeholder string
	// Prev, Next and Done label the steppers and the close button.
	Prev, Next, Done string
	// Of joins position and total in the counter, as "3 of 12".
	Of string
	// NoMatches shows when a non-empty query finds nothing (caller copy).
	NoMatches string
}

// FindBar is the styled sibling of ui.FindBar: while open is true it draws a query
// field, a match counter and previous/next/done buttons; when open is false it
// returns an empty element. The app owns the search: it counts matches and points
// current at the one it shows. Enter steps to the next match, Shift+Enter to the
// previous, Escape closes. Changed reports a match switch or a new query so the app
// can recount and scroll the shown match into view — the same split ui.FindBar uses.
func FindBar(open *bool, query *string, matches int, current *int, o FindBarOptions) ui.Element {
	c := ui.Current()
	if open == nil || query == nil || current == nil {
		panic("input: FindBar needs open, query and current")
	}
	opt := o
	if opt.Placeholder == "" {
		opt.Placeholder = "Find"
	}
	if opt.Prev == "" {
		opt.Prev = "Previous match"
	}
	if opt.Next == "" {
		opt.Next = "Next match"
	}
	if opt.Done == "" {
		opt.Done = "Done"
	}
	if opt.Of == "" {
		opt.Of = "of"
	}
	if opt.NoMatches == "" {
		opt.NoMatches = "No matches"
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !*open {
		// Closed: an element that paints nothing, exactly as the native bar does.
		return ui.Box()
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Padding(theme.InsetChip.Pad()))
	// step moves current by delta, wrapping at both ends like the native bar, and
	// only reports a change when it actually lands on a different match.
	step := func(delta int) {
		if matches <= 0 {
			return
		}
		next := (*current + delta) % matches
		if next < 0 {
			next += matches
		}
		if next != *current {
			*current = next
			root.SetChanged()
		}
	}
	root.Label("Find").Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.TextInputBase(query).Placeholder(opt.Placeholder).Style(s.Grow(1), s.Basis(0), s.Padding(0, t.Space(1))).Label(opt.Placeholder)
		field.AutoFocus()
		field.OnTextKey(func(k ui.TextKey) bool {
			switch k.Key {
			case ui.KeyEnter:
				if k.Mods&ui.Shift != 0 {
					step(-1)
				} else {
					step(1)
				}
				return true
			case ui.KeyEscape:
				*open = false
				root.SetChanged()
				return true
			}
			return false
		})
		if changed(root, field) {
			// A new query restarts at the first match; the app recounts and the
			// counter refreshes on the next build.
			*current = 0
		}
		count := ""
		switch {
		case matches > 0:
			count = strconv.Itoa(*current+1) + " " + opt.Of + " " + strconv.Itoa(matches)
		case *query != "":
			count = opt.NoMatches
		}
		if count != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(count).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
		}
		prev := findStepper(opt.Prev, "chevron-up", matches == 0)
		kit.Click(prev, sound.Tap, func() {
			step(-1)
		})
		next := findStepper(opt.Next, "chevron-down", matches == 0)
		kit.Click(next, sound.Tap, func() {
			step(1)
		})
		done := findStepper(opt.Done, "x", false)
		kit.Click(done, sound.Close, func() {
			*open = false
			root.SetChanged()
		})
	})
	return root
}

// findStepper is one of a FindBar's square icon buttons. Off disables it without
// removing it, so the row never jitters as matches come and go.
func findStepper(label, glyph string, off bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted)).Disabled(off))
	b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return b
}
