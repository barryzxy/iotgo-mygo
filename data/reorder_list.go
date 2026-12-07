package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReorderListOptions tune a ReorderList.
type ReorderListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// ReorderList rows drag, or move by Alt+arrows.
func ReorderList(label string, items *[]string, o ReorderListOptions) ui.Element {
	c := ui.Current()
	if label == "" || items == nil {
		panic(fmt.Sprintf("data: ReorderList %q needs items", label))
	}
	unique("ReorderList", label, *items)
	t := c.Theme()
	// TODO(mygo 1.0): .Height(height(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	sel := ui.Local(root, "chosen", func() int { return -1 })
	if *sel >= len(*items) {
		*sel = -1
	}
	place := func(rows []int, to int) {
		*items = move(*items, rows, to)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("ReorderList", "moved", "rows", len(rows), "to", to)
	}
	list.Selected, list.RoundRows, list.Reorder = sel, true, place
	list.Key = func(i int) any { return (*items)[i] }
	root.Children(func() {
		l := ui.List(list, len(*items), func(i int) {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			slides(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())), i).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text((*items)[i]).Style(s.SingleLine(true))
			})
		}).Label(label).Style(s.Grow(1))
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch at := *sel; {
		case at > 0 && l.Shortcut(ui.Alt, ui.KeyUp):
			place([]int{at}, at-1)
		case at >= 0 && at < len(*items)-1 && l.Shortcut(ui.Alt, ui.KeyDown):
			place([]int{at}, at+2)
		}
	})
	return root
}
