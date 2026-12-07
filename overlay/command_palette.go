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
	openSig := hostOpen(root, open)
	st := newSearchState(openSig, nil)
	recency := fuzzy.NewRecency()
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if !openSig.Get() {
			openSig.Set(true)
			root.SetChanged()
		}
	})
	openSigDialog := dialog(root, open, t.Space(120), label, nil, func() {
		field := ui.SearchField(st.q)
		field.Label(label)
		field.Style(s.Width(s.Fill))
		results(root, field, st, len(commands), func(i int) string { return commands[i].Label },
			func(int) string { return "" }, nil, func(i int) {
				*chosen = i
				openSig.Set(false)
				recency.Touch(commands[i].Label)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("CommandPalette", "chose", "index", i)
			}, o.Empty, func(i int) float64 { return recency.Bonus(commands[i].Label) })
	})
	onClosed(openSigDialog, func() { root.SetChanged() })
	moved(openSig, "CommandPalette", func() { sound.Play(sound.Open) }, nil)
	return root
}
