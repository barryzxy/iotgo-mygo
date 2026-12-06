package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
func FindBar(c *ui.Context, open *bool, query *string, matches int, current *int, o FindBarOptions) ui.Element {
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
	if !*open {
		// Closed: an element that paints nothing, exactly as the native bar does.
		return ui.Box(c)
	}
	t := c.Theme()
	root := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(t.Space(1)).
		Radius(t.Radius).Background(t.Background).Border(1, t.Border).
		Padding(theme.InsetChip.Pad(c))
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
		field := ui.TextInputBase(c, query).Grow(1).Basis(0).Placeholder(opt.Placeholder).
			Padding(0, t.Space(1)).Label(opt.Placeholder)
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
			kit.Muted(c, count).FontSize(t.Rem(0.85)).Shrink(0)
		}
		if prev := findStepper(c, opt.Prev, "chevron-up", matches == 0); kit.Clicked(prev, sound.Tap) {
			step(-1)
		}
		if next := findStepper(c, opt.Next, "chevron-down", matches == 0); kit.Clicked(next, sound.Tap) {
			step(1)
		}
		if done := findStepper(c, opt.Done, "x", false); kit.Clicked(done, sound.Close) {
			*open = false
			root.SetChanged()
		}
	})
	return root
}

// findStepper is one of a FindBar's square icon buttons. Off disables it without
// removing it, so the row never jitters as matches come and go.
func findStepper(c *ui.Context, label, glyph string, off bool) ui.Element {
	t := c.Theme()
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(t.Space(6), t.Space(6)).
		Center().Radius(t.Radius).TextColor(t.TextMuted).Disabled(off))
	b.Children(func() { ui.Icon(c, icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx) })
	return b
}
