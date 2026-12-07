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
	t := c.Theme()
	root := frame(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	draft := ui.Local(root, "draft", func() string { return "" })
	drafted := ui.Local(root, "drafted", func() [2]int { return [2]int{-1, -1} })
	if *at != *drafted {
		*drafted = *at
		if at[0] >= 0 {
			*draft = rows[at[0]][at[1]]
		}
	}
	root.Children(func() {
		head(root, "EditTable", cols, nil, nil)
		body(root, list, len(rows), o.Height, func(i int) {
			line(hovered(false), cols, nil, func(col int) {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if *at == [2]int{i, col} {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(*at)
					in := ui.TextInput(draft).Label(cols[col].Title).Style(s.Width(s.Fill)).AutoFocus()
					// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
					// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
					switch {
					case in.Submitted():
						rows[i][col], *at = *draft, [2]int{-1, -1}
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("EditTable", "saved", "row", i, "column", col)
					case in.Shortcut(0, ui.KeyEscape):
						*at = [2]int{-1, -1}
						root.SetChanged()
						// The editor leaves with the change discarded.
						sound.Play(sound.Close)
						kit.Log("EditTable", "cancelled")
					}
					return
				}
				side := s.Start
				if cols[col].End {
					side = s.End
				}
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(fmt.Sprintf(o.Edit, cols[col].Title, i+1)).Style(s.Width(s.Fill), s.Justify(side), s.Padding(t.Space(1), 0), s.Radius(t.Radius/2))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					ui.Text(rows[i][col]).Style(s.SingleLine(true))
				})
				if kit.Clicked(b, sound.Open) {
					*at, *draft, *drafted = [2]int{i, col}, rows[i][col], [2]int{i, col}
					root.SetChanged()
					kit.Log("EditTable", "editing", "row", i, "column", col)
				}
			})
		})
	})
	return root
}
