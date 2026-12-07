package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Change is how a DiffRow changed.
type Change uint8

// The four changes.
const (
	ChangeSame Change = iota
	ChangeAdded
	ChangeRemoved
	ChangeEdited
)

// DiffRow is cells now, and Before when edited.
type DiffRow struct {
	Change        Change
	Cells, Before []string
}

// DiffTableOptions tune a DiffTable.
type DiffTableOptions struct {
	// Added, Removed and Edited name the marks.
	Added, Removed, Edited string
}

// DiffTable tints rows by change, striking old values.
func DiffTable(label string, cols []Column, rows []DiffRow, o DiffTableOptions) ui.Element {
	c := ui.Current()
	columns("DiffTable", label, cols)
	for _, r := range rows {
		if r.Change > ChangeEdited || len(r.Cells) != len(cols) || (r.Change == ChangeEdited) != (len(r.Before) == len(cols)) {
			panic(fmt.Sprintf("data: DiffTable %q rows need a known change and a cell per column, before only when edited", label))
		}
	}
	def(&o.Added, "Added")
	def(&o.Removed, "Removed")
	def(&o.Edited, "Changed")
	t := c.Theme()
	look := map[Change]struct {
		ink        s.Color
		mark, name string
	}{
		ChangeSame:    {s.Palette.TextMuted, "", ""},
		ChangeAdded:   {s.Palette.Success, "+", o.Added},
		ChangeRemoved: {s.Palette.Danger, "−", o.Removed},
		ChangeEdited:  {s.Palette.Warning, "~", o.Edited},
	}
	root := frame(label)
	root.Children(func() {
		head(root, "DiffTable", cols, nil, func() {
			// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(4)), s.NoShrink(true))
		})
		for i, r := range rows {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			l := look[r.Change]
			// TODO(mygo 1.0): .Background(l.ink.Alpha(0.1 * unit(r.Change != ChangeSame))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Background(l.ink.Alpha(0.1 * unit(r.Change != ChangeSame))))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*30*time.Millisecond)
			line(row, cols, func() {
				// TODO(mygo 1.0): .TextColor(l.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(l.mark).Style(s.FontWeight(s.Bold), s.TextColor(l.ink), s.Width(t.Space(4)), s.NoShrink(true)).Label(l.name)
			}, func(col int) {
				if r.Change == ChangeEdited && r.Before[col] != r.Cells[col] {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5))).Children(func() {
						kit.Muted(r.Before[col]).Style(s.Strikethrough(true), s.SingleLine(true))
						ui.Text(r.Cells[col]).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					})
					return
				}
				cell := ui.Text(r.Cells[col]).Style(s.SingleLine(true))
				if r.Change == ChangeRemoved {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
					cell.Strikethrough().Style(s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
	return root
}
