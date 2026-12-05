package button

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// ShortcutButtonOptions tune a ShortcutButton.
type ShortcutButtonOptions struct {
	// Disabled blocks click and shortcut activation.
	Disabled bool
	// Platform 决定 mod 映射与键名显示；零值 HotkeyAuto 读取当前 OS。
	Platform hotkey.Platform
	// Variant 选择键帽样式；零值 Filled。
	Variant hotkey.Variant
}

// ShortcutButton shows a hotkey on the button and fires on click or that key.
//
// keys 用 hotkey 的标准字符串（如 "mod+s"），显示与触发共用同一份，调用方
// 不必再分别传 mods/key/键名；解析交给 hotkey 包，全库一套规则。
func ShortcutButton(c *ui.Context, label string, keys string, o ShortcutButtonOptions) ui.Element {
	if label == "" || keys == "" {
		panic("button: ShortcutButton needs a label and keys")
	}
	t := c.Theme()
	mods, key, bound := hotkey.Binding(keys, o.Platform)
	root := textBase(c, label).Border(1, t.Border).Background(t.Surface).Disabled(o.Disabled)
	root.Children(func() {
		ui.Text(c, label).SingleLine()
		hotkey.Caps(c, keys, hotkey.Options{Variant: o.Variant, Compact: true, Platform: o.Platform})
	})
	if !o.Disabled && !root.IsDisabled() && (root.Clicked() || (bound && c.Shortcut(mods, key))) {
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("ShortcutButton", "activated")
	}
	return root
}
