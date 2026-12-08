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
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	ids := ui.NewSignal(&rows{})
	keys := (*ids).keys(len(*items))
	return root.Children(func() {
		gone := -1
		for i, key := range keys {
			box := ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			box.Transition(rowMotion()).Children(func() {
				was := (*items)[i]
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(3))).Children(func() { group(i, &(*items)[i]) })
				if (*items)[i] != was {
					root.SetChanged()
				}
				cross(fmt.Sprintf(o.Remove, i+1)).OnClick(func() {
					gone = i
				})
			})
		}
		plain(o.Add).Style(s.AlignSelf(s.Start)).OnClick(func() {
			var zero T
			*items = append(*items, zero)
			(*ids).add()
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("Repeater", "add", "count", len(*items))
		})
		if gone >= 0 {
			*items = append((*items)[:gone], (*items)[gone+1:]...)
			(*ids).drop(gone)
			root.SetChanged()
			sound.Play(sound.Delete)
			kit.Log("Repeater", "remove", "count", len(*items))
		}
	})
}
