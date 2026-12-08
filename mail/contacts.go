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
	t := ui.Untrack(c.Theme)
	// sel mirrors *selected, so a row knows whether it is the one on without
	// the view running again.
	sel := ptrString(selected)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList)
	root.Children(func() {
		if len(sorted) == 0 {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("users", 16)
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
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				kit.Muted(letter).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(0, t.Space(2.5)))
				for _, p := range group {
					on := func() bool { return sel.Get() == p.ID }
					r := row(p.Name, on)
					kit.Stagger(root, r, n).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							avatar(p.Name, 8)
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								meta := p.Email
								if p.Role != "" {
									meta = p.Role
								}
								kit.Muted(meta).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
						})
					}).Key(p.ID)

					n++
					kit.Click(r, sound.Select, func() {
						if on() {
							return
						}
						sel.Set(p.ID)
						root.SetChanged()
						kit.Log("Contacts", "selected")
					})
				}
			}).Key(letter)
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
