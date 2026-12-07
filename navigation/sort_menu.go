package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortMenuOptions tune a SortMenu.
type SortMenuOptions struct {
	Ascending, Descending string
}

// SortMenu picks a sort key and direction; the arrow turns.
func SortMenu(label string, keys []string, key *int, desc, open *bool, o SortMenuOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(keys) == 0 || key == nil || desc == nil || open == nil || !valid(*key, len(keys)) {
		panic(fmt.Sprintf("navigation: SortMenu %q needs keys, a key, a direction and open", label))
	}
	def(&o.Ascending, "Ascending")
	def(&o.Descending, "Descending")
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	was, shownKey, shownDesc := *open, *key, *desc
	pick := func(event string, value int) {
		*open = false
		root.SetChanged()
		kit.Log("SortMenu", event, "value", value)
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Text(keys[*key]).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			arrow := ui.Icon(icon.Must("arrow-up")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			arrow.Style(s.Rotate(180 * arrow.AnimateTo("turn", unit(*desc), ui.Snappy)))
		})
		popup(trigger, open, func() {
			// TODO(mygo 1.0): .Width(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(0.5))).Children(func() {
				for i, k := range keys {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					kit.Click(checked(k, i == shownKey, nil), sound.Select, func() {
						*key = i
						pick("key", i)
					})
				}
				ui.Box().Key("rule").Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				for i, name := range []string{o.Ascending, o.Descending} {
					c.Key(fmt.Sprint("dir", i))
					kit.Click(checked(name, shownDesc == (i == 1), nil), sound.Select, func() {
						*desc = i == 1
						pick("direction", i)
					})
				}
			})
		})
	})
	reopened(root, was, *open, "SortMenu")
	return root
}
