package choice

import (
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiDropdown is a select of checks with a count.
func MultiDropdown(label string, options []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("MultiDropdown", label), options)
	subset(who("MultiDropdown", label), options, selected)
	if label == "" {
		panic("choice: " + who("MultiDropdown", label) + " needs a label")
	}
	t := c.Theme()
	root := ui.ButtonBase().Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*open = !*open
	})
	n := len(*selected)
	trigger(root, *open, 0, func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			count := kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.85)), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := count.AnimateTo("shown", unit(n > 0), ui.Bouncy)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			count.Scale(k, k).Style(ui.LiveOpacity(min(max(k, 0), 1)))
		})
	})
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	ui.PopoverBase(root, open, func(p ui.Element) {
		// TODO(mygo 1.0): .MinWidth(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel(p).Style(s.MinWidth(w))
		optionList(func() {
			for _, option := range options {
				on := slices.Contains(*selected, option)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(option)
				// TODO(mygo 1.0): ui.CheckboxBase takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.CheckboxBase(&on).Label(option).Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.Surface.Alpha(unit(row.Hovered())), quick))
				shown := on
				row.Children(func() {
					box(row, shown, false)
					ui.Text(option).Style(s.SingleLine(true))
				})
				if kit.Changed(row, sound.Toggle) {
					*selected = flip(*selected, option)
					root.SetChanged()
					kit.Log("MultiDropdown", "toggled", "count", len(*selected))
				}
			}
		})
	})
	return root
}
