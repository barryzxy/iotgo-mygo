package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DevToolsPanelOptions tunes the inspection overlay.
type DevToolsPanelOptions struct {
	// Graph supplies node counts for the summary line.
	Graph *FlowGraph
	// Show gates the panel; its × button clears the flag.
	Show *bool
	// Change runs when the panel closes.
	Change func()
}

// DevToolsPanel is the floating inspector: viewport, selection, change log.
//
// It reads only what editState already keeps, so it costs no extra
// bookkeeping and cannot drift from what the canvas actually drew.
func DevToolsPanel(st *EditorState, o DevToolsPanelOptions) (root ui.Element) {
	c := ui.Current()
	t := c.Theme()
	if o.Show == nil {
		panic("diagram: DevToolsPanel needs Show")
	}
	root = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
	if !*o.Show {
		if st.devWas {
			// The × is not the only way out, so the leaving sounds here.
			sound.Play(sound.Close)
		}
		st.devWas = false
		return root
	}
	// One chime per opening, as NodeSearch does: the panel is rebuilt every
	// frame, so the latch rides shared editor state.
	if !st.devWas {
		sound.Play(sound.Open)
		st.devWas = true
	}
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	card := panel(240).Style(s.Padding(t.Space(2), t.Space(2.5)))
	// Dock bottom-right: the top-left of a canvas belongs to its nodes,
	// and an inspector that eats clicks there breaks dragging on first use.
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End)).PassThrough(true).Children(func() {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			card.Style(s.Margin(0, 8, 8, 0))
			card.Children(func() {
				devHead(st, o)
				devViewport(st, o)
				devLog(st)
			})
		})
	})
	return root
}

// devHead draws the title row with its close button.
func devHead(st *EditorState, o DevToolsPanelOptions) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text("FLOW DEVTOOLS").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(s.Palette.TextMuted))
		x := pressFace(ui.ButtonBase().Style(s.Width(20), s.Height(20)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*0.6), s.Cursor(s.CursorPointer)).Label("\u00d7").Tooltip("close devtools"))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if x.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			x.Style(s.Background(s.Palette.SurfaceHover))
		}
		// TODO(mygo 1.0): this handler changes *o.Show, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		x.OnClick(func() {
			*o.Show = false
			poke(o.Change)
		})
	})
}

// devViewport prints camera numbers plus the graph size it is looking at.
func devViewport(st *EditorState, o DevToolsPanelOptions) {
	px, py := st.Pan()
	nodes, edges := 0, 0
	if o.Graph != nil {
		nodes, edges = len(o.Graph.Nodes), len(o.Graph.Edges)
	}
	ui.Textf("x %.0f  y %.0f  zoom %.2f", px, py, st.Zoom()).
		Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
	ui.Textf("%d nodes  %d edges", nodes, edges).
		Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
	sel := st.Selected()
	if sel == "" {
		sel = "none"
	}
	ui.Text("selected: "+sel).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
}

// devLog prints the last four edits, newest first, like a scrollback.
func devLog(st *EditorState) {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(st.Log) == 0 {
		ui.Text("Interact with the canvas…").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		return
	}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for i := len(st.Log) - 1; i >= 0 && i >= len(st.Log)-4; i-- {
		ev := st.Log[i]
		ui.Text("• "+ev.Kind+" "+ev.Target+" "+ev.Detail).
			Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
	}
}
