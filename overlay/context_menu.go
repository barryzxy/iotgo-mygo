package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenu opens a styled menu where target is right-clicked.
//
// 开与关都交给 1.0 的菜单底座：右键（Button 1，0.x 的 2 早不是次键了）、菜单键
// 与 Shift+F10 都从它进来，开在按下处、把焦点交给第一行，Escape 与点外面关，关完
// 把焦点还回去。自己接 OnPointer 只能等到 0.x 的键号，右键永远不会开。
func ContextMenu(label string, target ui.Element, list []MenuItem, chosen *int, open *bool) ui.Element {
	items("ContextMenu", label, list, chosen)
	if open == nil {
		panic("overlay: ContextMenu needs open")
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	// 打勾的那行跟宿主的 *chosen 走：底座每次开门都重建面板，读一次快照也够，
	// 但宿主可能在门关着时移动它，所以按信号读。
	mark := hostInt(root, chosen)
	m := ui.ContextMenuBase(target, openSig)
	m.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Label(label)
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		entries(list, mark.Get, func(i int) {
			*chosen = i
			openSig.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ContextMenu", "chose", "index", i)
		})
	})
	ui.Watch(openSig.Get, func(v, was bool) {
		if v != was {
			root.SetChanged()
		}
	})
	moved(openSig, "ContextMenu", func() { sound.Play(sound.Open) }, nil)
	return root
}
