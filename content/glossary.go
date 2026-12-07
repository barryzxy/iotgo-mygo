package content

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Term is a word and its meaning.
type Term struct{ Word, Meaning string }

// GlossaryOptions title the glossary.
type GlossaryOptions struct{ Title string }

// Glossary lists terms under their first letter.
func Glossary(terms []Term, o GlossaryOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Glossary")
	words := make([]string, len(terms))
	for i, tm := range terms {
		if strings.TrimSpace(tm.Meaning) == "" {
			panic(fmt.Sprintf("content: Glossary term %q needs a meaning", tm.Word))
		}
		words[i] = tm.Word
	}
	unique("Glossary", words)
	if len(terms) == 0 {
		panic(fmt.Sprintf("content: Glossary %q needs terms", o.Title))
	}
	sorted := slices.Clone(terms)
	// Letter first keeps groups in letter order.
	slices.SortStableFunc(sorted, func(a, b Term) int {
		if x, y := letter(a.Word), letter(b.Word); x != y {
			return strings.Compare(x, y)
		}
		return strings.Compare(strings.ToLower(a.Word), strings.ToLower(b.Word))
	})
	var letters []string
	for _, tm := range sorted {
		if l := letter(tm.Word); !slices.Contains(letters, l) {
			letters = append(letters, l)
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(theme.InsetCard.Pad())).Role(ui.RoleList)
	root.Children(func() {
		head("book-open", o.Title)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1))).Children(func() {
			for _, l := range letters {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(l).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(t.Space(6)), s.TextAlign(s.Center), s.Padding(t.Space(0.5), 0), s.Radius(t.Radius), s.Background(s.Palette.
					Accent.Alpha(0.1)))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		groups := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
		groups.Children(func() {
			for i, l := range letters {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(l))
				// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				g := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Start))
				kit.Stagger(groups, g, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(l).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(t.Space(7)), s.NoShrink(true))
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(3))).Children(func() {
						for _, tm := range sorted {
							if letter(tm.Word) != l {
								continue
							}
							c.Key(strconv.Quote(tm.Word))
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleListItem).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(tm.Word).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(tm.Meaning).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
							})
						}
					})
				})
			}
		})
	})
	return root
}

// letter is a word's group: its first letter, or "#".
func letter(word string) string {
	if r, _ := utf8.DecodeRuneInString(strings.TrimSpace(word)); unicode.IsLetter(r) {
		return string(unicode.ToUpper(r))
	}
	return "#"
}
