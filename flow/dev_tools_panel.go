package flow

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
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
func DevToolsPanel(c *ui.Context, st *EditorState, o DevToolsPanelOptions) (root ui.Element) {
	t := c.Theme()
	if o.Show == nil {
		panic("diagram: DevToolsPanel needs Show")
	}
	root = ui.Box(c).Fill().PassThrough()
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
	card := panel(c, 240).Padding(t.Space(2), t.Space(2.5))
	// Dock bottom-right: the top-left of a canvas belongs to its nodes,
	// and an inspector that eats clicks there breaks dragging on first use.
	root.Children(func() {
		ui.Column(c).Fill().PassThrough().AlignItems(ui.End).Justify(ui.End).Children(func() {
			card.Margin(0, 8, 8, 0)
			card.Children(func() {
				devHead(c, st, o)
				devViewport(c, st, o)
				devLog(c, st)
			})
		})
	})
	return root
}

// devHead draws the title row with its close button.
func devHead(c *ui.Context, st *EditorState, o DevToolsPanelOptions) {
	t := c.Theme()
	ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, "FLOW DEVTOOLS").FontSize(10).FontWeight(700).TextColor(t.TextMuted)
		x := pressFace(ui.ButtonBase(c).Size(20, 20).Center().Label("\u00d7").Tooltip("close devtools").
			Radius(t.Radius * 0.6).Cursor(ui.CursorPointer))
		if x.Hovered() {
			x.Background(t.SurfaceHover)
		}
		if x.Clicked() {
			*o.Show = false
			poke(c, o.Change)
		}
	})
}

// devViewport prints camera numbers plus the graph size it is looking at.
func devViewport(c *ui.Context, st *EditorState, o DevToolsPanelOptions) {
	t := c.Theme()
	px, py := st.Pan()
	nodes, edges := 0, 0
	if o.Graph != nil {
		nodes, edges = len(o.Graph.Nodes), len(o.Graph.Edges)
	}
	ui.Text(c, fmt.Sprintf("x %.0f  y %.0f  zoom %.2f", px, py, st.Zoom())).
		FontSize(10.5).TextColor(t.TextMuted)
	ui.Text(c, fmt.Sprintf("%d nodes  %d edges", nodes, edges)).
		FontSize(10.5).TextColor(t.TextMuted)
	sel := st.Selected()
	if sel == "" {
		sel = "none"
	}
	ui.Text(c, "selected: "+sel).FontSize(10.5).TextColor(t.TextMuted)
}

// devLog prints the last four edits, newest first, like a scrollback.
func devLog(c *ui.Context, st *EditorState) {
	t := c.Theme()
	if len(st.Log) == 0 {
		ui.Text(c, "Interact with the canvas…").FontSize(10).TextColor(t.TextMuted)
		return
	}
	for i := len(st.Log) - 1; i >= 0 && i >= len(st.Log)-4; i-- {
		ev := st.Log[i]
		ui.Text(c, "• "+ev.Kind+" "+ev.Target+" "+ev.Detail).
			FontSize(10).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
	}
}
