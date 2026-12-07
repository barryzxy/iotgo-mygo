package mail

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactsOptions word the empty list.
type ContactsOptions struct{ Empty string }

// Contacts lists people under letters and selects one; cue Select.
func Contacts(contacts []Contact, selected *string, o ContactsOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("mail: Contacts needs selection")
	}
	def(&o.Empty, "No contacts")
	ids := make([]string, len(contacts))
	for i, p := range contacts {
		validContact("Contacts", p)
		ids[i] = p.ID
	}
	unique("Contacts", ids)
	sorted := slices.Clone(contacts)
	slices.SortStableFunc(sorted, func(a, b Contact) int {
		return cmp.Or(strings.Compare(initial(a.Name), initial(b.Name)), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList)
	root.Children(func() {
		if len(sorted) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("users", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
			})
		}
		n := 0
		for start := 0; start < len(sorted); {
			letter := initial(sorted[start].Name)
			end := start
			for end < len(sorted) && initial(sorted[end].Name) == letter {
				end++
			}
			group := sorted[start:end]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(letter)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(letter).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(0, t.Space(2.5)))
				for _, p := range group {
					c.Key(p.ID)
					on := *selected == p.ID
					r := row(p.Name, on)
					kit.Stagger(root, r, n).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							avatar(p.Name, 8)
							// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								meta := p.Email
								if p.Role != "" {
									meta = p.Role
								}
								// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(meta).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
						})
					})
					n++
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if r.Clicked() && !on {
						*selected = p.ID
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Contacts", "selected")
					}
				}
			})
			start = end
		}
	})
	return root
}

// initial is a name's first letter, upper case.
func initial(name string) string {
	r, _ := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r))
}
