package data

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeRow is cells with nested rows.
type TreeRow struct {
	Cells    []string
	Children []TreeRow
}

// TreeTableOptions tune a TreeTable.
type TreeTableOptions struct {
	// Expand takes the row's first cell.
	Expand string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// shownRow is a row in view, with depth and path.
type shownRow struct {
	row   *TreeRow
	depth int
	path  string
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// TreeTable is an outline table; paths join with "/".
func TreeTable(label string, cols []Column, rows []TreeRow, open *ui.Selection[string], o TreeTableOptions) ui.Element {
	c := ui.Current()
	columns("TreeTable", label, cols)
	if open == nil {
		panic(fmt.Sprintf("data: TreeTable %q needs open rows", label))
	}
	def(&o.Expand, "Expand %s")
	t := c.Theme()
	var shown []shownRow
	var walk func(rs []TreeRow, depth int, at string)
	walk = func(rs []TreeRow, depth int, at string) {
		seen := map[string]bool{}
		for i := range rs {
			r := &rs[i]
			name := ""
			if len(r.Cells) == len(cols) {
				name = r.Cells[0]
			}
			if name == "" || strings.Contains(name, "/") || seen[name] {
				panic(fmt.Sprintf("data: TreeTable %q rows need a cell per column and unique first cells without /", label))
			}
			seen[name] = true
			path := at + name
			shown = append(shown, shownRow{r, depth, path})
			if open.Has(path) {
				walk(r.Children, depth+1, path+"/")
			}
		}
	}
	walk(rows, 0, "")
	root := frame(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	list.Key = func(i int) any { return shown[i].path }
	root.Children(func() {
		head(root, "TreeTable", cols, nil, nil)
		body(root, list, len(shown), o.Height, func(i int) {
			s := shown[i]
			line(hovered(false), cols, nil, func(col int) {
				if col > 0 {
					ui.Text(s.row.Cells[col]).Style(style.SingleLine(true))
					return
				}
				// TODO(mygo 1.0): .Width(t.Space(4) * float32(s.depth)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(t.Space(4)*float32(s.depth)), style.NoShrink(true))
				if len(s.row.Children) == 0 {
					// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Width(t.Space(6)), style.NoShrink(true))
				} else {
					on := open.Has(s.path)
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Expand, s.row.Cells[0])).Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).Expanded(on)
					b.Children(func() { chevron(on) })
					b.OnClick(func() {
						toggle(open, s.path)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("TreeTable", "toggled", "depth", s.depth, "open", !on)
					})
				}
				ui.Text(s.row.Cells[0]).Style(style.SingleLine(true))
			})
		})
	})
	return root
}
