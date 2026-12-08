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
	t := ui.Untrack(c.Theme)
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
	var dlg *leaving
	dlg = dialog(root, openSig, t.Space(120), dialogOpts{Label: label}, func() {
		field := ui.SearchField(st.q)
		field.Label(label)
		field.Style(s.Width(s.Fill))
		name := func(i int) string { return commands[i].Label }
		group := func(int) string { return "" }
		bonus := func(i int) float64 { return recency.Bonus(commands[i].Label) }
		pick := func(i int) {
			*chosen = i
			dlg.Choose()
			recency.Touch(commands[i].Label)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("CommandPalette", "chose", "index", i)
		}
		// 字段只在开门时存在，键按 nil 的 live 常开。
		st.keys(field, nil, func(q string) []int { return hits(q, len(commands), name, group, bonus) }, pick)
		results(st, len(commands), name, group, nil, pick, o.Empty, bonus)
	})
	// 选中的那条自己报（上面），dim 与 Escape 那条由底座报。
	moved(openSig, "CommandPalette", func() { sound.Play(sound.Open) }, nil)
	return root
}
