package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight is a quoted passage and note; Tint is 0–3.
type Highlight struct {
	Quote, Note, Where string
	Tint               int
}

// NotesOptions word the list; Count takes a number.
type NotesOptions struct{ Title, Count, One, Empty string }

// Notes lists highlights, each with its note.
func Notes(items []Highlight, o NotesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Highlights")
	quotes := make([]string, len(items))
	for i, h := range items {
		if strings.TrimSpace(h.Quote) == "" || h.Tint < 0 || h.Tint > 3 {
			panic(fmt.Sprintf("learn: Notes %q highlight %d needs a quote and a tint of 0 to 3", o.Title, i))
		}
		quotes[i] = h.Quote
	}
	unique("Notes", quotes)
	def(&o.Count, "%d highlights")
	def(&o.One, "1 highlight")
	def(&o.Empty, "No highlights yet")
	t := c.Theme()
	inks := [...]s.Color{s.Palette.Warning, s.Palette.Success, s.Palette.Accent, s.Palette.Danger}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		count := fmt.Sprintf(o.Count, len(items))
		if len(items) == 1 {
			count = o.One
		}
		kit.CardHead("highlighter", o.Title, func() { kit.Chip(count, s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		list.Children(func() {
			if len(items) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(5)), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("highlighter", 24)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.TextAlign(s.Center))
				})
			}
			for i, h := range items {
				ink := inks[h.Tint]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(0.75)), s.Height(s.Fill), s.Radius(999), s.Background(ink))
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(ink.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius*0.6), s.Background(ink.Alpha(0.16))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(h.Quote).Style(s.Font("serif"), s.FontSize(t.Rem(0.86)), s.Width(s.Fill))
						})
						if h.Note != "" {
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Start)).Children(func() {
								glyph("sticky-note", 14).Style(s.TextColor(s.Palette.TextMuted))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(h.Note).Style(s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0))
							})
						}
						if h.Where != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(h.Where).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
				})
			}
		})
	})
	return root
}
