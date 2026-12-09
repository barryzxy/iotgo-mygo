package input

import "github.com/egoist/mygo/ui"

// PinInputOptions 调整 PinInput。
type PinInputOptions struct {
	// Label 是 hidden input 的文案。
	Label string
}

// PinInput 是masked digit boxes with popping dots。
func PinInput(value *string, length int, o PinInputOptions) ui.Element {
	if o.Label == "" {
		o.Label = "PIN"
	}
	return codeInput(o.Label, value, length, true, false)
}
