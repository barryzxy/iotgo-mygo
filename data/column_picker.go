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

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// ColumnPicker shows, hides and reorders columns.
func ColumnPicker(label string, order *[]string, hidden *ui.Selection[string]) ui.Element {
	c := ui.Current()
	if label == "" || order == nil || hidden == nil || len(*order) == 0 {
		panic(fmt.Sprintf("data: ColumnPicker %q needs columns and hidden ones", label))
	}
	unique("ColumnPicker", label, *order)
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(64)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	sel := ui.Local(root, "chosen", func() int { return -1 })
	if *sel >= len(*order) {
		*sel = -1
	}
	place := func(rows []int, to int) {
		*order = move(*order, rows, to)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("ColumnPicker", "moved", "to", to)
	}
	list.Selected, list.RoundRows, list.Reorder = sel, true, place
	list.Key = func(i int) any { return (*order)[i] }
	root.Children(func() {
		l := ui.List(list, len(*order), func(i int) {
			name := (*order)[i]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			slides(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())), i).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				on := !hidden.Has(name)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				checkbox(name, &on, false).OnChange(func() {
					toggle(hidden, name)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ColumnPicker", "shown", "index", i, "on", on)
				})
				// TODO(mygo 1.0): .Opacity(0.5 + 0.5*unit(on)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.Grow(1), s.SingleLine(true), s.Opacity(0.5+0.5*unit(on)))
			})
		}).Label(label)
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch at := *sel; {
		case at > 0 && l.Shortcut(ui.Alt, ui.KeyUp):
			place([]int{at}, at-1)
		case at >= 0 && at < len(*order)-1 && l.Shortcut(ui.Alt, ui.KeyDown):
			place([]int{at}, at+2)
		}
	})
	return root
}
