package data

import (
	"fmt"
	"slices"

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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// A moved row is a change of the list's items, which is the one
	// thing a 1.0 list hears: the rows themselves are the names, so
	// their keys stay with them while they travel.
	rows := track(items)
	sel := ui.NewSignal("")
	place := func(picked []int, to int) {
		rows.Set(move(rows.Peek(), picked, to))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("ReorderList", "moved", "rows", len(picked), "to", to)
	}
	root.Children(func() {
		l := ui.List(rows, func(name string) string { return name }, func(name string, _ ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(name).Style(s.SingleLine(true))
			})
		}).Label(label).Select(sel).MoveAnimation(settle).Reorder(place)
		l.Style(s.Grow(1))
		// Alt with an arrow moves the row the keyboard stands on, one place up
		// or down: the list reports the click, the key is the caller's.
		up := func() {
			at := slices.Index(rows.Peek(), sel.Peek())
			if at > 0 {
				place([]int{at}, at-1)
			}
		}
		down := func() {
			at := slices.Index(rows.Peek(), sel.Peek())
			if at >= 0 && at < len(rows.Peek())-1 {
				place([]int{at}, at+2)
			}
		}
		l.OnShortcut(ui.Alt, ui.KeyUp, up)
		l.OnShortcut(ui.Alt, ui.KeyDown, down)
	})
	return root
}
