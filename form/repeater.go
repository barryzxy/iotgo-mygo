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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	ids := ui.Local(root, "rows", func() *rows { return &rows{} })
	keys := (*ids).keys(len(*items))
	return root.Children(func() {
		gone := -1
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, key := range keys {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			box := ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			box.Transition(rowMotion()).Children(func() {
				was := (*items)[i]
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(3))).Children(func() { group(i, &(*items)[i]) })
				if (*items)[i] != was {
					root.SetChanged()
				}
				// TODO(mygo 1.0): this handler changes gone, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				cross(fmt.Sprintf(o.Remove, i+1)).OnClick(func() {
					gone = i
				})
			})
		}
		// TODO(mygo 1.0): this handler changes *items, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
