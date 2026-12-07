package flow

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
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
func NodeSearch(st *EditorState, o NodeSearchOptions) (root ui.Element) {
	if o.Show == nil || o.Graph == nil {
		panic("diagram: NodeSearch needs Show and Graph")
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !*o.Show {
		if st.searchWas {
			// Folding away is heard too, however the host cleared the flag.
			sound.Play(sound.Close)
		}
		st.searchWas = false // reset so the next open chimes again
		return ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true)
	}
	// Chime only on the closed-to-open edge; a rebuild-per-frame component
	// must not fire its cue every pass. The flag rides shared editor state
	// so it survives the panel element being rebuilt each frame.
	if !st.searchWas {
		sound.Play(sound.Open)
		st.searchWas = true
	}
	root = panel(296).Style(s.Overflow(s.Clip))
	root.Children(func() {
		searchHead(st, o, root)
		searchRows(st, o)
	})
	return root
}

// searchHead draws the query field row with its close button.
func searchHead(st *EditorState, o NodeSearchOptions, box ui.Element) {
	c := ui.Current()
	t := c.Theme()
	box.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Percent(100)), s.Padding(t.Space(2), t.Space(2.5)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep st.Search in a *ui.Signal and pass it
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.TextInput(&st.Search).
					Placeholder("Search nodes…").Style(s.Grow(1), s.MinWidth(0), s.Height(26), s.Padding(0, t.Space(2)), s.Radius(t.Radius*0.6), s.Background(s.Palette.
					Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border), s.TextColor(s.Palette.
					Text))
				x := pressFace(ui.ButtonBase().Style(s.Width(22), s.Height(22)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*0.6), s.Cursor(s.CursorPointer)).Label("×").Tooltip("close"))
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
	})
}

// searchRows lists up to Limit nodes whose label, id, or position match.
func searchRows(st *EditorState, o NodeSearchOptions) {
	c := ui.Current()
	t := c.Theme()
	limit := o.Limit
	if limit <= 0 {
		limit = 8
	}
	q := strings.ToLower(strings.TrimSpace(st.Search))
	ui.ScrollView().Style(s.Width(s.Percent(100)), s.MaxHeight(200)).Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(t.Space(1.5)), s.Gap(t.Space(0.5))).Children(func() {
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
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := pressFace(ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius*0.6), s.Align(s.Center), s.Justify(s.SpaceBetween), s.FontSize(12), s.TextColor(s.Palette.
					Text), s.Cursor(s.CursorPointer)).Label(nodeTitle(n)))
				row.Children(func() {
					ui.Text("id · "+id).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if row.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(s.Background(s.Palette.SurfaceHover))
				}
				// TODO(mygo 1.0): this handler changes *o.Show, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					st.pick(o.Graph, id)
					*o.Show = false
					sound.Play(sound.Select)
					poke(o.Change)
				})
			}
			if shown == 0 {
				ui.Text("No matching nodes").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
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
