package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/egoist/mygo/ui"
)

// LoadingTable is a table head over sheen rows.
func LoadingTable(label string, cols []Column, rows int) ui.Element {
	c := ui.Current()
	columns("LoadingTable", label, cols)
	if rows <= 0 {
		panic(fmt.Sprintf("data: LoadingTable %q needs rows", label))
	}
	t := c.Theme()
	root := frame(label).Role(ui.RoleProgress).Range(0, 1, -1)
	return root.Children(func() {
		head(root, "LoadingTable", cols, nil, nil)
		for i := range rows {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			line(ui.Row(), cols, nil, func(int) { feedback.Skeleton().Height(t.Space(3)) })
		}
	})
}
