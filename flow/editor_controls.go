package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// EditorControlsOptions tunes the floating control strip.
type EditorControlsOptions struct {
	// Graph lets undo, redo, and fit roll this graph; nil hides them.
	Graph *FlowGraph
	// Labels are the words the squares name themselves with, for a screen
	// reader and for tests. Left alone they speak English, as the screen's own
	// toolbar does; an app that translates hands over the same set it gives a
	// Diagram, so one bar is not half in two languages.
	Labels Labels
	// ZoomStep scales one click, as React Flow's default 1.2.
	ZoomStep float64
	// Change runs after any button lands its camera move.
	Change func()
}

// EditorControls is a floating strip that zooms, fits, and rolls the graph.
//
// It builds as a sibling of the NodeEditor canvas through o.Controls, so a
// click edits shared state and the rebuild repaints the canvas in one pass.
func EditorControls(c *ui.Context, st *EditorState, o EditorControlsOptions) (root ui.Element) {
	t := c.Theme()
	step := o.ZoomStep
	if step <= 1 {
		step = 1.2
	}
	l := withDefaults(o.Labels)
	root = ui.Box(c).Gap(t.Space(1)).AlignItems(ui.Center).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius).
		Padding(t.Space(1), t.Space(1.5)).
		Shadow(0, 4, 12, 0, ui.RGB(0, 0, 0).Alpha(0.18))
	root.Children(func() {
		controlBtn(c, "\u2212", l.ZoomOut, func() {
			st.zoomBy(1 / step)
			poke(c, o.Change)
		})
		controlBtn(c, "+", l.ZoomIn, func() {
			st.zoomBy(step)
			poke(c, o.Change)
		})
		if o.Graph != nil {
			controlBtn(c, "\u229a", l.Fit, func() {
				st.fit(o.Graph)
				poke(c, o.Change)
			})
		}
		if o.Graph != nil && o.Graph.hist != nil {
			controlBtn(c, "\u21a9", l.Undo, func() {
				if o.Graph.Undo() {
					st.note("undo", "", "from controls")
					poke(c, o.Change)
				}
			})
			controlBtn(c, "\u21aa", l.Redo, func() {
				if o.Graph.Redo() {
					st.note("redo", "", "from controls")
					poke(c, o.Change)
				}
			})
		}
	})
	return root
}

// controlBtn draws one square button that only edits shared state.
//
// The glyph is what the eye gets and the
// tip is what the screen reader and a
// test get, since a node's Label names it for assistive technology and paints
// nothing: a button that only sets Label is an empty square.
func controlBtn(c *ui.Context, glyph, tip string, run func()) {
	t := c.Theme()
	btn := pressFace(ui.ButtonBase(c).Size(24, 24).Radius(t.Radius * 0.6).Center().Label(tip).
		Tooltip(tip).Cursor(ui.CursorPointer))
	btn.Children(func() {
		ui.Text(c, glyph).TextColor(t.Text)
	})
	if btn.Hovered() {
		btn.Background(t.SurfaceHover)
	}
	if btn.Clicked() {
		sound.Play(sound.Pop)
		run()
	}
}
