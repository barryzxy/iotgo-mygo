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
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	list := ui.NewSignal(ui.ListState{})
	sel := ui.NewSignal(-1)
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
			slides(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())), i).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text((*items)[i]).Style(s.SingleLine(true))
			})
		}).Label(label).Style(s.Grow(1))
		switch at := *sel; {
		case at > 0 && l.Shortcut(ui.Alt, ui.KeyUp):
			place([]int{at}, at-1)
		case at >= 0 && at < len(*items)-1 && l.Shortcut(ui.Alt, ui.KeyDown):
			place([]int{at}, at+2)
		}
	})
	return root
}
