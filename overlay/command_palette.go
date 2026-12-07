package overlay

import (
	"github.com/barryzxy/iotgo-mygo/fuzzy"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommandPaletteOptions tune a CommandPalette.
type CommandPaletteOptions struct {
	// Empty shows when no command matches.
	Empty string
}

// CommandPalette opens on Cmd+K and filters commands as typed.
func CommandPalette(label string, commands []MenuItem, chosen *int, open *bool, o CommandPaletteOptions) ui.Element {
	c := ui.Current()
	items("CommandPalette", label, commands, chosen)
	if open == nil {
		panic("overlay: CommandPalette needs open")
	}
	def(&o.Empty, "No matching commands")
	t := c.Theme()
	root := ui.Box()
	query := searchText(root, *open)
	// recency lifts recently chosen commands up the list.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	recency := ui.Local(root, "recency", func() *fuzzy.Recency { return fuzzy.NewRecency() })
	// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
	if c.Shortcut(ui.Cmd, ui.KeyK) && !*open {
		*open = true
		root.SetChanged()
	}
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(120), label, nil, func() {
		field := ui.SearchField(query).Label(label).Style(s.Width(s.Fill))
		results(root, field, *query, len(commands), func(i int) string { return commands[i].Label },
			func(int) string { return "" }, nil, func(i int) {
				*chosen, *open = i, false
				(*recency).Touch(commands[i].Label)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("CommandPalette", "chose", "index", i)
			}, o.Empty, func(i int) float64 { return (*recency).Bonus(commands[i].Label) })
	}).Dismissed() {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "CommandPalette"); opened {
		sound.Play(sound.Open)
	}
	return root
}
