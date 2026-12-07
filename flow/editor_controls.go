package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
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
func EditorControls(st *EditorState, o EditorControlsOptions) (root ui.Element) {
	c := ui.Current()
	t := c.Theme()
	step := o.ZoomStep
	if step <= 1 {
		step = 1.2
	}
	l := withDefaults(o.Labels)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(s.RGB(0, 0, 0).Alpha(0.18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Box().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius), s.Padding(t.Space(1), t.Space(1.5)), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.18)}))
	root.Children(func() {
		controlBtn("\u2212", l.ZoomOut, func() {
			st.zoomBy(1 / step)
			poke(o.Change)
		})
		controlBtn("+", l.ZoomIn, func() {
			st.zoomBy(step)
			poke(o.Change)
		})
		if o.Graph != nil {
			controlBtn("\u229a", l.Fit, func() {
				st.fit(o.Graph)
				poke(o.Change)
			})
		}
		if o.Graph != nil && o.Graph.hist != nil {
			controlBtn("\u21a9", l.Undo, func() {
				if o.Graph.Undo() {
					st.note("undo", "", "from controls")
					poke(o.Change)
				}
			})
			controlBtn("\u21aa", l.Redo, func() {
				if o.Graph.Redo() {
					st.note("redo", "", "from controls")
					poke(o.Change)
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
func controlBtn(glyph, tip string, run func()) {
	c := ui.Current()
	t := c.Theme()
	btn := pressFace(ui.ButtonBase().Style(s.Width(24), s.Height(24)).Style(s.Radius(t.Radius*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(tip).
		Tooltip(tip))
	btn.Children(func() {
		ui.Text(glyph).Style(s.TextColor(s.Palette.Text))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if btn.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Style(s.Background(s.Palette.SurfaceHover))
	}
	btn.OnClick(func() {
		sound.Play(sound.Pop)
		run()
	})
}
