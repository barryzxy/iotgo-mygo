package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingTable 是表头加骨架闪烁行的表。
func LoadingTable(label string, cols []Column, rows int) ui.Element {
	c := ui.Current()
	columns("LoadingTable", label, cols)
	if rows <= 0 {
		panic(fmt.Sprintf("data: LoadingTable %q needs rows", label))
	}
	t := ui.Untrack(c.Theme)
	root := frame(label).Role(ui.RoleProgress).Range(0, 1, -1)
	return root.Children(func() {
		head(root, "LoadingTable", cols, nil, nil, nil)
		for i := range rows {
			line(ui.Row(), cols, nil, func(int) {
				feedback.Skeleton().Style(s.Height(t.Space(3)))
			}).Key(i)
		}
	})
}
