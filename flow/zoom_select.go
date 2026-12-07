package flow

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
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
func ZoomSelect(st *EditorState, o ZoomSelectOptions) (root ui.Element) {
	c := ui.Current()
	t := c.Theme()
	if o.Open == nil {
		panic("diagram: ZoomSelect needs Open")
	}
	pct := strconv.Itoa(int(st.Zoom()*100 + 0.5))
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = panel(104).Style(s.Padding(t.Space(1)))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !*o.Open {
		// Collapsed, the panel still reports where the camera stands so
		// the host's trigger can show it without reading the state type.
		root.Children(func() {
			ui.Text(pct+"%").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		return root
	}
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, lv := range zoomLevels() {
			item := lv
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := pressFace(ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Height(24), s.Padding(0, t.Space(2)), s.Radius(t.Radius*0.6), s.Align(s.Center), s.FontSize(11.5), s.TextColor(s.Palette.
				Text), s.Cursor(s.CursorPointer)).Label(item.label),
			)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if row.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Style(s.Background(s.Palette.SurfaceHover))
			}
			row.OnClick(func() {
				applyZoom(st, o, item)
			})
		}
	})
	return root
}

// applyZoom lands one picked level and closes the popup the host owns.
func applyZoom(st *EditorState, o ZoomSelectOptions, item zoomLevel) {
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
	poke(o.Change)
}
