package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropdownButton flips its chevron and opens a menu panel.
func DropdownButton(label string, items []string, open *bool, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || open == nil || selected == nil || *selected < -1 || *selected >= len(items) {
		panic("button: DropdownButton needs a label, items and state")
	}
	t := c.Theme()
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).Expanded(*open)
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*open = !*open
		root.SetChanged()
		if *open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log("DropdownButton", "toggled", "open", *open)
	})
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		chevron := ui.Icon(icon.Must("chevron-down")).Size(theme.IconSizePx, theme.IconSizePx)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		chevron.Rotate(chevron.AnimateTo("flip", 180*unit(*open), ui.Snappy))
	})
	panel := ui.Popover(root, open, func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
			for i, item := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				row := ui.Button(item).Style(s.Width(s.Fill), s.Justify(s.Start))
				if kit.Clicked(row, sound.Tap) {
					*selected = i
					*open = false
					root.SetChanged()
					kit.Log("DropdownButton", "selected", "index", i)
				}
			}
		})
	})
	if panel.Dismissed() {
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("DropdownButton", "dismissed")
	}
	return root
}
