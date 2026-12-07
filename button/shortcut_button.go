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
}

// ShortcutButton is a Button that also fires on its own key.
//
// keys 用 hotkey 的标准字符串（如 "mod+s"）。怎么画归 Button 按键形分档：裸单键
// 的键帽进脸，组合键退到 tooltip 并在按住揭示键时浮出；本件只负责多听一个键。
//
// 听键是消费式的，一次只给一个控件，所以同一个键不要再交给 hotkey.Bindings.Dispatch
// 或宿主的 OnWindowShortcut，否则后画的那半边永远拿不到。一屏要绑好几个动作时，
// 用 Bindings 集中派发、控件那边只传 ButtonOptions.Keys。
func ShortcutButton(label string, keys string, o ShortcutButtonOptions) ui.Element {
	c := ui.Current()
	if label == "" || keys == "" {
		panic("button: ShortcutButton needs a label and keys")
	}
	b := Button(label, ButtonOptions{Variant: ButtonQuiet, Disabled: o.Disabled, Keys: keys})
	mods, key, bound := hotkey.Binding(keys, o.Platform)
	// 禁用时连 c.Shortcut 都不问：把键吃掉又什么都不做，等于把这个键从别的
	// 监听者手里偷走了。
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if b.IsDisabled() {
		return b
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
	if clicked := b.Clicked(); clicked || (bound && c.Shortcut(mods, key)) {
		b.SetChanged()
		// 点击那一路 Button 已经响过一声，只有键这一路要自己补。
		if !clicked {
			sound.Play(sound.Tap)
		}
		kit.Log("ShortcutButton", "activated")
	}
	return b
}
