package marketing

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Versus is one feature row; Us and Them mark it.
type Versus struct {
	Feature  string
	Us, Them bool
}

// VersusTableOptions word the table; Yes and No name the marks.
type VersusTableOptions struct{ Title, Yes, No string }

// VersusTable compares us with them.
func VersusTable(us, them string, rows []Versus, o VersusTableOptions) ui.Element {
	c := ui.Current()
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	if strings.TrimSpace(us) == "" || strings.TrimSpace(them) == "" || us == them || len(rows) == 0 {
		panic(fmt.Sprintf("marketing: VersusTable %q needs two different names and rows", o.Title))
	}
	features := make([]string, len(rows))
	for i, r := range rows {
		features[i] = r.Feature
	}
	unique("VersusTable", features)
	t := c.Theme()
	col := t.Space(20)
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleTable)
	mark := func(has, ours bool) {
		// TODO(mygo 1.0): .Width(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.06 * unit(ours))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(col), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.06*unit(ours)))).Children(func() {
			name, ink := "x", s.Palette.TextMuted
			if has {
				name, ink = "check", s.Palette.Success
			}
			label := o.No
			if has {
				label = o.Yes
			}
			glyph(name, 16).Style(s.TextColor(ink)).Label(label)
		})
	}
	root.Children(func() {
		if o.Title != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.Padding(t.Space(4), t.Space(4), t.Space(2), t.Space(4)))
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
			for i, name := range [2]string{us, them} {
				ours := i == 0
				ink := s.Palette.TextMuted
				if ours {
					ink = s.Palette.Accent
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.06 * unit(ours))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(col), s.NoShrink(true), s.TextAlign(s.Center), s.Padding(t.Space(2.5), t.Space(1)), s.Background(s.Palette.
					Accent.Alpha(0.06*unit(ours))), s.SingleLine(true))
			}
		})
		list := ui.Column().Style(s.Width(s.Fill))
		list.Children(func() {
			for i, r := range rows {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(r.Feature))
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Role(ui.RoleRow)
				if i < len(rows)-1 {
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					row.BorderWidth(0, 0, 1, 0).BorderColor(s.Palette.Border)
				}
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(r.Feature).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0), s.Padding(t.Space(2.5), t.Space(4)))
					mark(r.Us, true)
					mark(r.Them, false)
				})
			}
		})
	})
	return root
}
