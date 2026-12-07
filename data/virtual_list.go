package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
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
}

// VirtualList builds rows in view; chosen may be nil.
func VirtualList(label string, n int, chosen *int, row func(i int), o VirtualListOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 0 || row == nil || (chosen != nil && (*chosen < -1 || *chosen >= n)) {
		panic(fmt.Sprintf("data: VirtualList %q needs a row count, rows and a choice in range", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Height(height(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	list := o.State
	if list == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
		list = ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	}
	list.Selected, list.RoundRows = chosen, true
	// The knob belongs to the list, not to whatever wraps it:
	// a host that paints a chosen row itself, on top of what
	// the list paints, gives the choice two looks, and the
	// focus picks which one shows. Set it here so State stays
	// an escape hatch rather than the main road.
	list.KeepAccent = o.KeepAccent
	// Same reason as KeepAccent: the row's drag is the list's business, so
	// a host passing its own State cannot lose the option by accident, and
	// a list built without one must not keep a value maker from before.
	list.DragRows = o.DragRows
	root.Children(func() {
		l := ui.List(list, n, func(i int) {
			pad := o.RowPadding
			if pad == 0 {
				pad = theme.InsetRow
			}
			// TODO(mygo 1.0): .Padding(pad.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			r := ui.Row().Style(s.Width(s.Fill), s.Padding(pad.Pad()))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(r, s.Transform{Y: t.Space(2)}, 0).Children(func() { row(i) })
		}).Label(label).Style(s.Grow(1))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		l.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			// chosen may be nil, so the index is only read when there is one.
			if chosen != nil {
				kit.Log("VirtualList", "chose", "index", *chosen)
			} else {
				kit.Log("VirtualList", "moved")
			}
		})
	})
	return root
}
