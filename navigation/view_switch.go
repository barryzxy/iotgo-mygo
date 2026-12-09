package navigation

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// ViewSwitchOptions name the three 视图。
type ViewSwitchOptions struct {
	List, Grid, Board string
}

// ViewSwitch 选择a list, grid or board view by icon。
func ViewSwitch(label string, view *int, o ViewSwitchOptions) ui.Element {
	def(&o.List, "List")
	def(&o.Grid, "Grid")
	def(&o.Board, "Board")
	items := []choice.SegmentItem{{Label: o.List, Icon: "list"}, {Label: o.Grid, Icon: "layout-grid"}, {Label: o.Board, Icon: "kanban"}}
	root := choice.IconSegments(label, items, view)
	root.OnChange(func() {
		kit.Log("ViewSwitch", "switched", "index", *view)
	})
	return root
}
