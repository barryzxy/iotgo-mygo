package input

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiCombo adds chosen items as removable chips.
func MultiCombo(label string, chosen *[]string, options []string) ui.Element {
	c := ui.Current()
	if chosen == nil || len(options) == 0 {
		panic("input: MultiCombo needs chosen items and options")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	draft := ui.Local(root, "draft", func() string { return "" })
	return root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(*chosen) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				for i, item := range *chosen {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := ui.Row().Key(i).Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.12)), s.TextColor(s.Palette.
						Accent))
					chip.Children(func() {
						ui.Text(item)
						remove := ui.ButtonBase().Label("Remove " + item).Style(s.TextColor(s.Palette.Accent))
						kit.Press(remove).Children(func() { ui.Text("×") })
						kit.Click(remove, sound.Delete, func() {
							*chosen = slices.Delete(*chosen, i, i+1)
							root.SetChanged()
							kit.Log("MultiCombo", "removed", "count", len(*chosen))
						})
					})
				}
			})
		}
		combo := ui.Combobox(draft, options).Label(label).Style(s.Width(s.Fill))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		combo.OnChange(func() {
			if slices.Contains(options, *draft) {
				*chosen = append(*chosen, *draft)
				*draft = ""
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("MultiCombo", "added", "count", len(*chosen))
			}
		})
	})
}
