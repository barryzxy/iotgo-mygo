package flow

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// ZoomSelectOptions tunes the zoom dropdown.
type ZoomSelectOptions struct {
	// Graph powers the Best Fit entry; without it the entry is dropped.
	Graph *FlowGraph
	// Open gates the popup; the host flips it from its trigger button.
	Open *bool
	// Change runs after a level lands on the camera.
	Change func()
}

// zoomLevel is one entry of the dropdown, zero meaning fit-the-graph.
type zoomLevel struct {
	label string
	value float64
}

// zoomLevels are React Flow's fixed picks, fit first like their menu.
func zoomLevels() []zoomLevel {
	return []zoomLevel{
		{"Best Fit", 0}, {"50%", 0.5}, {"75%", 0.75},
		{"100%", 1}, {"150%", 1.5}, {"200%", 2},
	}
}

// ZoomSelect is the dropdown that pins the camera to a chosen scale.
func ZoomSelect(c *ui.Context, st *EditorState, o ZoomSelectOptions) (root ui.Element) {
	t := c.Theme()
	if o.Open == nil {
		panic("diagram: ZoomSelect needs Open")
	}
	pct := strconv.Itoa(int(st.Zoom()*100 + 0.5))
	root = panel(c, 104).Padding(t.Space(1))
	if !*o.Open {
		// Collapsed, the panel still reports where the camera stands so
		// the host's trigger can show it without reading the state type.
		root.Children(func() {
			ui.Text(c, pct+"%").FontSize(11).TextColor(t.TextMuted)
		})
		return root
	}
	root.Children(func() {
		for _, lv := range zoomLevels() {
			item := lv
			row := pressFace(ui.ButtonBase(c).WidthPercent(100).Height(24).Padding(0, t.Space(2)).
				Radius(t.Radius * 0.6).AlignItems(ui.Center).Label(item.label).
				FontSize(11.5).TextColor(t.Text).Cursor(ui.CursorPointer))
			if row.Hovered() {
				row.Background(t.SurfaceHover)
			}
			if row.Clicked() {
				applyZoom(c, st, o, item)
			}
		}
	})
	return root
}

// applyZoom lands one picked level and closes the popup the host owns.
func applyZoom(c *ui.Context, st *EditorState, o ZoomSelectOptions, item zoomLevel) {
	if item.value == 0 && o.Graph != nil {
		st.fit(o.Graph)
	} else if item.value > 0 {
		st.setZoom(item.value)
	} else {
		return
	}
	*o.Open = false
	sound.Play(sound.Select)
	st.note("zoom", item.label, "camera pinned")
	poke(c, o.Change)
}
