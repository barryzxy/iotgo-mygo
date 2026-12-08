package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RepeaterOptions tune a Repeater.
type RepeaterOptions struct {
	// Add is button copy; Remove formats the group number in.
	Add, Remove string
}

// Repeater adds and removes groups of fields, one per item.
func Repeater[T comparable](items *[]T, group func(i int, item *T), o RepeaterOptions) ui.Element {
	c := ui.Current()
	if items == nil || group == nil {
		panic("form: Repeater needs items and a group")
	}
	def(&o.Add, "Add another")
	def(&o.Remove, "Remove group %d")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// The groups are the caller's own items: each add or remove renews every
	// key, so a group never points into a spot another item took.
	ids := &rows{}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	return root.Children(func() {
		ui.For(func() []int {
			rev.Get()
			return ids.keys(len(*items))
		}, func(key int) int { return key }, func(key int) {
			i := ids.at(key)
			if i < 0 || i >= len(*items) {
				return
			}
			box := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			box.Style(rowMotion()...).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(3))).Children(func() { group(i, &(*items)[i]) })
				kit.Click(cross(fmt.Sprintf(o.Remove, i+1)), sound.Delete, func() {
					*items = append((*items)[:i], (*items)[i+1:]...)
					ids.reset()
					bump()
					kit.Log("Repeater", "remove", "count", len(*items))
				})
			})
		})
		kit.Click(plain(o.Add).Style(s.AlignSelf(s.Start)), sound.Pop, func() {
			var zero T
			*items = append(*items, zero)
			ids.reset()
			bump()
			kit.Log("Repeater", "add", "count", len(*items))
		})
	})
}
