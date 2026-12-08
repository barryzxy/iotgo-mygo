package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditTableOptions tune an EditTable.
type EditTableOptions struct {
	// Edit takes the column and row number.
	Edit string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// EditTable edits cells in place; at is -1, -1 idle.
func EditTable(label string, cols []Column, rows [][]string, at *[2]int, o EditTableOptions) ui.Element {
	c := ui.Current()
	columns("EditTable", label, cols)
	if at == nil || at[0] < -1 || at[0] >= len(rows) || at[1] < -1 || at[1] >= len(cols) || (at[0] < 0) != (at[1] < 0) {
		panic(fmt.Sprintf("data: EditTable %q needs a cell in the table or -1, -1", label))
	}
	for _, r := range rows {
		if len(r) != len(cols) {
			panic(fmt.Sprintf("data: EditTable %q rows need a cell per column", label))
		}
	}
	def(&o.Edit, "Edit %s, row %d")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	// where the editor is follows the field either way: opening a cell writes
	// it, and a cell the app chose from the outside reaches the view a tick
	// later.
	where := host(at)
	// The draft starts at the cell that is open, given to the signal
	// as it is made: a write while the view is built would only
	// report, never start one.
	start := ""
	if at[0] >= 0 {
		start = rows[at[0]][at[1]]
	}
	draft := ui.NewSignal(start)
	// Opening a cell copies its text into the draft, so Escape throws the edit
	// away without touching the row.
	ui.Watch(where.Get, func(v, was [2]int) {
		if v != was && v[0] >= 0 {
			draft.Set(rows[v[0]][v[1]])
		}
	})
	root.Children(func() {
		head(root, "EditTable", cols, nil, nil)
		body(root, len(rows), o.Height, picks{}, func(i int) {
			line(hovered(nil), cols, nil, func(col int) {
				// Each cell shows its text or its editor as where says: 1.0's
				// view is assembled once, so the choice of the two is a bound
				// branch rather than a build-time test.
				ui.Show(func() bool { return where.Get() == [2]int{i, col} }, func() {
					in := ui.TextInput(draft)
					in.Label(cols[col].Title)
					in.OnSubmit(func() {
						rows[i][col] = draft.Peek()
						where.Set([2]int{-1, -1})
						sound.Play(sound.Success)
						kit.Log("EditTable", "saved", "row", i, "column", col)
					})
					in.OnShortcut(0, ui.KeyEscape, func() {
						where.Set([2]int{-1, -1})
						// The editor leaves with the change discarded.
						sound.Play(sound.Close)
						kit.Log("EditTable", "cancelled")
					})
					in.AutoFocus()
					in.Style(s.Width(s.Fill))
				}, func() {
					side := s.Start
					if cols[col].End {
						side = s.End
					}
					b := ui.ButtonBase().Label(fmt.Sprintf(o.Edit, cols[col].Title, i+1)).Style(s.Width(s.Fill), s.Justify(side), s.Padding(t.Space(1), 0), s.Radius(t.Radius/2))
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
					}, ui.Snappy).Get)).Children(func() {
						// The text reads the row as it paints, so a save shows
						// the new cell without the table being made again.
						ui.Text(func() string { return rows[i][col] }).Style(s.SingleLine(true))
					})
					kit.Click(b, sound.Open, func() {
						where.Set([2]int{i, col})
						kit.Log("EditTable", "editing", "row", i, "column", col)
					})
				})
			})
		})
	})
	return root
}
