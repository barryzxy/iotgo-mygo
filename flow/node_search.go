package flow

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// NodeSearchOptions tunes the search palette.
type NodeSearchOptions struct {
	// Graph supplies the nodes the query filters.
	Graph *FlowGraph
	// Show gates the palette; the × button and a pick clear it.
	Show *bool
	// Limit caps the result rows; zero means eight.
	Limit int
	// Change runs after a node is picked.
	Change func()
}

// NodeSearch is the Ctrl+K palette that finds a node and centers it.
//
// The host owns the shortcut: it flips Show from its own key handling,
// because an overlay here must not register shortcuts during a pass.
func NodeSearch(c *ui.Context, st *EditorState, o NodeSearchOptions) (root ui.Element) {
	if o.Show == nil || o.Graph == nil {
		panic("diagram: NodeSearch needs Show and Graph")
	}
	if !*o.Show {
		if st.searchWas {
			// Folding away is heard too, however the host cleared the flag.
			sound.Play(sound.Close)
		}
		st.searchWas = false // reset so the next open chimes again
		return ui.Box(c).Fill().PassThrough()
	}
	// Chime only on the closed-to-open edge; a rebuild-per-frame component
	// must not fire its cue every pass. The flag rides shared editor state
	// so it survives the panel element being rebuilt each frame.
	if !st.searchWas {
		sound.Play(sound.Open)
		st.searchWas = true
	}
	root = panel(c, 296).Clip()
	root.Children(func() {
		searchHead(c, st, o, root)
		searchRows(c, st, o)
	})
	return root
}

// searchHead draws the query field row with its close button.
func searchHead(c *ui.Context, st *EditorState, o NodeSearchOptions, box ui.Element) {
	t := c.Theme()
	box.Children(func() {
		ui.Row(c).WidthPercent(100).Padding(t.Space(2), t.Space(2.5)).Gap(t.Space(1.5)).
			AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).
			Children(func() {
				ui.TextInput(c, &st.Search).Grow(1).MinWidth(0).Height(26).
					Placeholder("Search nodes…").Padding(0, t.Space(2)).
					Radius(t.Radius*0.6).Background(t.Surface).Border(1, t.Border).
					TextColor(t.Text)
				x := pressFace(ui.ButtonBase(c).Size(22, 22).Center().Label("×").Tooltip("close").
					Radius(t.Radius * 0.6).Cursor(ui.CursorPointer))
				if x.Hovered() {
					x.Background(t.SurfaceHover)
				}
				if x.Clicked() {
					*o.Show = false
					poke(c, o.Change)
				}
			})
	})
}

// searchRows lists up to Limit nodes whose label, id, or position match.
func searchRows(c *ui.Context, st *EditorState, o NodeSearchOptions) {
	t := c.Theme()
	limit := o.Limit
	if limit <= 0 {
		limit = 8
	}
	q := strings.ToLower(strings.TrimSpace(st.Search))
	ui.Scroll(c).WidthPercent(100).MaxHeight(200).Children(func() {
		ui.Column(c).WidthPercent(100).Padding(t.Space(1.5)).Gap(t.Space(0.5)).Children(func() {
			shown := 0
			for _, n := range o.Graph.Nodes {
				if !nodeMatches(q, n) || shown >= limit {
					continue
				}
				shown++
				id := n.ID
				// The id chip doubles as the row's unique accessible name,
				// so hosts and tests can Find it without colliding with the
				// node labels the canvas painter draws.
				row := pressFace(ui.ButtonBase(c).WidthPercent(100).Padding(t.Space(1.5), t.Space(2)).
					Radius(t.Radius * 0.6).AlignItems(ui.Center).Justify(ui.SpaceBetween).
					Label(nodeTitle(n)).FontSize(12).TextColor(t.Text).Cursor(ui.CursorPointer))
				row.Children(func() {
					ui.Text(c, "id · "+id).FontSize(10).TextColor(t.TextMuted)
				})
				if row.Hovered() {
					row.Background(t.SurfaceHover)
				}
				if row.Clicked() {
					st.pick(o.Graph, id)
					*o.Show = false
					sound.Play(sound.Select)
					poke(c, o.Change)
				}
			}
			if shown == 0 {
				ui.Text(c, "No matching nodes").FontSize(11.5).TextColor(t.TextMuted)
			}
		})
	})
}

// nodeMatches filters by label or id, case-insensitive, empty matches all.
func nodeMatches(q string, n FlowNode) bool {
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(n.Label), q) ||
		strings.Contains(strings.ToLower(n.ID), q)
}

// nodeTitle falls back to the id so anonymous nodes stay findable.
func nodeTitle(n FlowNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.ID
}
