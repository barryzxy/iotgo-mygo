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

// ColumnPicker shows, hides and reorders columns.
func ColumnPicker(label string, order *[]string, hidden *ui.Set[string]) ui.Element {
	c := ui.Current()
	if label == "" || order == nil || hidden == nil || len(*order) == 0 {
		panic(fmt.Sprintf("data: ColumnPicker %q needs columns and hidden ones", label))
	}
	unique("ColumnPicker", label, *order)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(t.Space(64)))
	// The rows are the names, so a row keeps its place in the list
	// when the app shows or hides a column behind the component's back.
	names := track(order)
	sel := ui.NewSignal("")
	place := func(rows []int, to int) {
		names.Set(move(names.Peek(), rows, to))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("ColumnPicker", "moved", "to", to)
	}
	root.Children(func() {
		l := ui.List(names, func(name string) string { return name }, func(name string, _ ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())).Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// The box stands for the column's visibility, which the app may
				// change too, so it follows the set rather than the bool this
				// frame started with.
				on := mirror(func() bool { return !hidden.Has(name) })
				triBox(name, on, nil).OnChange(func() {
					if on.Get() {
						hidden.Delete(name)
					} else {
						hidden.Add(name)
					}
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ColumnPicker", "shown", "name", name, "on", on.Get())
				})
				ui.Text(name).Style(s.Grow(1), s.SingleLine(true)).
					Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.5 + 0.5*unit(on.Get()) }, ui.Snappy).Get))
			})
		}).Label(label).Select(sel).MoveAnimation(settle).Reorder(place)
		l.Style(s.Grow(1))
		// Alt with an arrow moves the row the list stands on, which is the one
		// the keyboard reached rather than a row the picker keeps itself.
		up := func() {
			at := slices.Index(names.Peek(), sel.Peek())
			if at > 0 {
				place([]int{at}, at-1)
			}
		}
		down := func() {
			at := slices.Index(names.Peek(), sel.Peek())
			if at >= 0 && at < len(names.Peek())-1 {
				place([]int{at}, at+2)
			}
		}
		l.OnShortcut(ui.Alt, ui.KeyUp, up)
		l.OnShortcut(ui.Alt, ui.KeyDown, down)
	})
	return root
}
