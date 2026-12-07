package navigation

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// ViewSwitchOptions name the three views.
type ViewSwitchOptions struct {
	List, Grid, Board string
}

// ViewSwitch picks a list, grid or board view by icon.
func ViewSwitch(label string, view *int, o ViewSwitchOptions) ui.Element {
	def(&o.List, "List")
	def(&o.Grid, "Grid")
	def(&o.Board, "Board")
	items := []choice.SegmentItem{{Label: o.List, Icon: "list"}, {Label: o.Grid, Icon: "layout-grid"}, {Label: o.Board, Icon: "kanban"}}
	root := choice.IconSegments(label, items, view)
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	root.OnChange(func() {
		kit.Log("ViewSwitch", "switched", "index", *view)
	})
	return root
}
