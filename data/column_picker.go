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

// ColumnPicker shows, hides and reorders columns.
func ColumnPicker(label string, order *[]string, hidden *ui.Selection[string]) ui.Element {
	c := ui.Current()
	if label == "" || order == nil || hidden == nil || len(*order) == 0 {
		panic(fmt.Sprintf("data: ColumnPicker %q needs columns and hidden ones", label))
	}
	unique("ColumnPicker", label, *order)
	t := c.Theme()
	root := ui.Column().Style(s.Width(t.Space(64)))
	list := ui.NewSignal(ui.ListState{})
	sel := ui.NewSignal(-1)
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
			slides(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())), i).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				on := !hidden.Has(name)
				checkbox(name, &on, false).OnChange(func() {
					toggle(hidden, name)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ColumnPicker", "shown", "index", i, "on", on)
				})
				ui.Text(name).Style(s.Grow(1), s.SingleLine(true), s.Opacity(0.5+0.5*unit(on)))
			})
		}).Label(label)
		switch at := *sel; {
		case at > 0 && l.Shortcut(ui.Alt, ui.KeyUp):
			place([]int{at}, at-1)
		case at >= 0 && at < len(*order)-1 && l.Shortcut(ui.Alt, ui.KeyDown):
			place([]int{at}, at+2)
		}
	})
	return root
}
