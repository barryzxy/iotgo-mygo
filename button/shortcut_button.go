package button

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// ShortcutButtonOptions tune a ShortcutButton.
type ShortcutButtonOptions struct {
	Disabled bool
	Platform hotkey.Platform
}

// ShortcutButton is a Button that also fires on its own key.
func ShortcutButton(label string, keys string, o ShortcutButtonOptions) ui.Element {
	if label == "" || keys == "" {
		panic("button: ShortcutButton needs a label and keys")
	}
	b := Button(label, ButtonOptions{Variant: ButtonQuiet, Disabled: o.Disabled, Keys: keys})
	if o.Disabled {
		return b
	}
	mods, key, bound := hotkey.Binding(keys, o.Platform)
	if bound {
		ui.Shortcut(mods, key, func() {
			sound.Play(sound.Tap)
			kit.Log("ShortcutButton", "activated")
		})
	}
	return b
}
