package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VirtualListOptions tune a VirtualList.
type VirtualListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
	// RowPadding overrides the per-row inset (default theme.InsetRow).
	// Dense trees and file lists use theme.InsetBar or theme.InsetChip to
	// tighten vertical space.
	RowPadding theme.Inset
	// KeepAccent paints the chosen row in the accent whatever holds the
	// keyboard focus. Without it the list follows AppKit: the accent marks
	// the list the arrows move, so a chosen row falls back to the theme's
	// pressed surface as soon as the focus leaves, and stops answering the
	// pointer too. Set it for a list whose keys another control takes, as a
	// file tree beside an editor or the results under a search field; the
	// row then keeps one look for one meaning, focus or not.
	KeepAccent bool
	// DragRows lets a row be dragged out of the list, as Element.Drag
	// drags a value: it hands the list's own row the value to carry, so
	// the row keeps answering clicks and keys while it can also be dragged
	// (a source set on an element inside the row takes the press, and the
	// row stops choosing). Return nil for rows that stay put.
	DragRows func(rows []int) any
	// Picked reports the row the user chose, as the index it stands at
	// this frame: a host keeps what the row means to it, a key or an
	// id, rather than the place a filter happens to give it.
	Picked func(row int)
}

// VirtualList builds rows in view. chosen may be nil, and the signal
// holds the row chosen, -1 for none: it is the list's own, so moving
// it moves the cursor without building the rows again, and a row the
// user takes writes it back. row draws a row, and is handed the list's
// own row element as well, which is where a context menu goes: the
// menu key opens the menu of the row the list chose, and the kernel
// asks that row, not what it holds.
func VirtualList(label string, n int, chosen *ui.Signal[int], row func(i int, r ui.ListRow), o VirtualListOptions) ui.Element {
	c := ui.Current()
	at := -1
	if chosen != nil {
		at = chosen.Peek()
	}
	if label == "" || n < 0 || row == nil || (chosen != nil && (at < -1 || at >= n)) {
		panic(fmt.Sprintf("data: VirtualList %q needs a row count, rows and a choice in range", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	root.Children(func() {
		l := ui.List(index(n), func(i int) int { return i }, func(i int, listRow ui.ListRow) {
			pad := o.RowPadding
			if pad == 0 {
				pad = theme.InsetRow
			}
			r := ui.Row().Style(s.Width(s.Fill), s.Padding(pad.Pad()))
			kit.Arrive(r, s.Transform{Y: t.Space(2)}, 0).Children(func() { row(i, listRow) })
		}).Label(label).Style(s.Grow(1))
		// The knob belongs to the list, not to whatever wraps it: a host that
		// paints a chosen row itself, on top of what the list paints, gives the
		// choice two looks, and the focus picks which one shows.
		if chosen != nil {
			l.Select(chosen)
		}
		if o.KeepAccent {
			l.KeepAccent()
		}
		if o.DragRows != nil {
			l.DragRows(o.DragRows)
		}
		l.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			// chosen may be nil, so the index is only read when there is one:
			// the signal holds the row the user just took, where the pointer
			// it mirrors lands a tick after this handler.
			if chosen != nil {
				at := chosen.Peek()
				kit.Log("VirtualList", "chose", "index", at)
				if o.Picked != nil {
					o.Picked(at)
				}
			} else {
				kit.Log("VirtualList", "moved")
			}
		})
	})
	return root
}
