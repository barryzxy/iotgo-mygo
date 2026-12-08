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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	draft := ui.NewSignal("")
	// revised counts every chip added or dropped; the row is redrawn from it,
	// since a slice of choices is not something a signal can hold.
	revised := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Dynamic(func() {
			revised.Get()
			if len(*chosen) == 0 {
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				for i, item := range *chosen {
					chip := ui.Row().Key(i)
					chip.Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
					chip.Children(func() {
						ui.Text(item)
						remove := ui.ButtonBase().Label("Remove " + item).Style(s.TextColor(s.Palette.Accent))
						kit.Press(remove).Children(func() { ui.Text("×") })
						kit.Click(remove, sound.Delete, func() {
							*chosen = slices.Delete(*chosen, i, i+1)
							revised.Set(revised.Peek() + 1)
							root.SetChanged()
							kit.Log("MultiCombo", "removed", "count", len(*chosen))
						})
					})
				}
			})
		})
		combo := ui.Combobox(draft, options).Label(label).Style(s.Width(s.Fill))
		combo.OnChange(func() {
			if text := draft.Get(); slices.Contains(options, text) {
				*chosen = append(*chosen, text)
				draft.Set("")
				revised.Set(revised.Peek() + 1)
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("MultiCombo", "added", "count", len(*chosen))
			}
		})
	})
}
