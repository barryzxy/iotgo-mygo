package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SelectTableOptions tune a SelectTable.
type SelectTableOptions struct {
	// All names the header check; Row takes the number.
	All, Row string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// SelectTable is a table with row checks.
func SelectTable(label string, cols []Column, n int, chosen *ui.Set[int], cell func(row, col int), o SelectTableOptions) ui.Element {
	columns("SelectTable", label, cols)
	if n < 0 || chosen == nil || cell == nil {
		panic(fmt.Sprintf("data: SelectTable %q needs a row count, a selection and cells", label))
	}
	def(&o.All, "Select all")
	def(&o.Row, "Select row %d")
	root := frame(label)
	changed := func(event string, args ...any) {
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("SelectTable", event, args...)
	}
	root.Children(func() {
		head(root, "SelectTable", cols, nil, func() {
			// The header box reads the set: ticking one row turns it mixed,
			// and ticking every row ticks it, without the build deciding.
			all := mirror(func() bool { return n > 0 && chosen.Len() == n })
			triBox(o.All, all, func() bool { return chosen.Len() > 0 && chosen.Len() < n }).OnChange(func() {
				for i := range n {
					if all.Get() {
						chosen.Add(i)
					} else {
						chosen.Delete(i)
					}
				}
				changed("all", "on", all.Get())
			})
		})
		body(root, n, o.Height, picks{}, func(i int) {
			on := mirror(func() bool { return chosen.Has(i) })
			line(hovered(func() bool { return chosen.Has(i) }), cols, func() {
				triBox(fmt.Sprintf(o.Row, i+1), on, nil).OnChange(func() {
					mark(chosen, i, on)
					changed("row", "index", i, "on", on.Get())
				})
			}, func(col int) { cell(i, col) })
		})
	})
	return root
}
