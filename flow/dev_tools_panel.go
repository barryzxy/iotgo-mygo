package flow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DevToolsPanelOptions tunes the inspection overlay.
type DevToolsPanelOptions struct {
	// Graph supplies node counts for the summary line.
	Graph *FlowGraph
	// Show gates the panel; its × button clears the flag.
	Show *ui.Signal[bool]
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
	// One chime for each opening and each folding away, however the panel was
	// closed. The card is rebuilt with every edit, so what the panel was
	// doing last is remembered in the state and not here.
	chime(&st.devUp, o.Show)
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// Dock bottom-right: the top-left of a canvas belongs to its nodes,
	// and an inspector that eats clicks there breaks dragging on first use.
	ui.Show(o.Show, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End)).PassThrough(true).Children(func() {
			// What the inspector prints is what the last edit left, so it is
			// made again inside a Dynamic as the count the editor keeps moves.
			ui.Dynamic(func() {
				st.following()
				card := panel(240).Style(s.Padding(t.Space(2), t.Space(2.5)), s.Margin(0, 8, 8, 0))
				card.Children(func() {
					devHead(st, o)
					devViewport(st, o)
					devLog(st)
				})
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
		x := pressFace(ui.ButtonBase().Style(s.Width(20), s.Height(20)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*0.6), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover))).Label("\u00d7").Tooltip("close devtools"))
		x.OnClick(func() {
			o.Show.Set(false)
			poke(st, o.Change)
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
	if len(st.Log) == 0 {
		ui.Text("Interact with the canvas…").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		return
	}
	for i := len(st.Log) - 1; i >= 0 && i >= len(st.Log)-4; i-- {
		ev := st.Log[i]
		ui.Text("• "+ev.Kind+" "+ev.Target+" "+ev.Detail).
			Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
	}
}
