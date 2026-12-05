package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// VirtualListOptions tune a VirtualList.
type VirtualListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
	// State keeps the list's own scroll, row identity and selection in the
	// host, so a list that is rebuilt for another page can be restored to the
	// row it stood on. Zero uses a state held under the element's key.
	State *ui.ListState
	// RowPadding overrides the per-row inset (default theme.InsetRow).
	// Dense trees and file lists use theme.InsetBar or theme.InsetChip to
	// tighten vertical space.
	RowPadding theme.Inset
}

// VirtualList builds rows in view; chosen may be nil.
func VirtualList(c *ui.Context, label string, n int, chosen *int, row func(i int), o VirtualListOptions) ui.Element {
	if label == "" || n < 0 || row == nil || (chosen != nil && (*chosen < -1 || *chosen >= n)) {
		panic(fmt.Sprintf("data: VirtualList %q needs a row count, rows and a choice in range", label))
	}
	t := c.Theme()
	root := ui.Column(c).FillWidth().Height(height(c, o.Height))
	list := o.State
	if list == nil {
		list = ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	}
	list.Selected, list.RoundRows = chosen, true
	root.Children(func() {
		l := ui.List(c, list, n, func(i int) {
			pad := o.RowPadding
			if pad == 0 {
				pad = theme.InsetRow
			}
			r := ui.Row(c).FillWidth().Padding(pad.Pad(c))
			kit.Arrive(r, ui.Pose{Y: t.Space(2), Fade: 1}, 0).Children(func() { row(i) })
		}).Label(label).Grow(1)
		if l.Changed() {
			root.SetChanged()
			sound.Play(sound.Select)
			// chosen may be nil, so the index is only read when there is one.
			if chosen != nil {
				kit.Log("VirtualList", "chose", "index", *chosen)
			} else {
				kit.Log("VirtualList", "moved")
			}
		}
	})
	return root
}
