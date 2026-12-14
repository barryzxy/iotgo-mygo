package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// SlashMenuOptions 调整 SlashMenu。
type SlashMenuOptions struct {
	// Empty 在无命令匹配时显示。
	Empty string
}

// SlashMenu 在调用方那颗字段下面弹出带图标的命令。
func SlashMenu(label string, field ui.Element, query func() string, commands []MenuItem, chosen *int, open *bool, o SlashMenuOptions) ui.Element {
	items("SlashMenu", label, commands, chosen)
	if open == nil {
		panic("overlay: SlashMenu needs open")
	}
	def(&o.Empty, "No matching commands")
	root := ui.Box()
	var openSig *ui.Signal[bool]
	openSig = suggest(root, field, label, query, len(commands), func(i int) string { return commands[i].Label },
		func(i int) string { return commands[i].Icon }, open, func(i int) {
			*chosen = i
			openSig.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("SlashMenu", "chose", "index", i)
		}, o.Empty)
	moved(openSig, "SlashMenu", nil, nil)
	return root
}
