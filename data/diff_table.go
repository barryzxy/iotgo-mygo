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

// DiffTableOptions 用于配置 DiffTable。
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
	t := ui.Untrack(c.Theme)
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
			ui.Box().Style(s.Width(t.Space(4)), s.NoShrink(true))
		}, nil)
		for i, r := range rows {
			l := look[r.Change]
			row := ui.Row().Style(s.Background(l.ink.Alpha(0.1 * unit(r.Change != ChangeSame))))
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*30*time.Millisecond).Key(i)

			line(row, cols, func() {
				ui.Text(l.mark).Style(s.FontWeight(s.Bold), s.TextColor(l.ink), s.Width(t.Space(4)), s.NoShrink(true)).Label(l.name)
			}, func(col int) {
				if r.Change == ChangeEdited && r.Before[col] != r.Cells[col] {
					ui.Row().Style(s.Gap(t.Space(1.5))).Children(func() {
						kit.Muted(r.Before[col]).Style(s.Strikethrough(true), s.SingleLine(true))
						ui.Text(r.Cells[col]).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					})
					return
				}
				cell := ui.Text(r.Cells[col]).Style(s.SingleLine(true))
				if r.Change == ChangeRemoved {
					cell.Style(s.Strikethrough(true)).Style(s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
	return root
}
