package input

import "github.com/egoist/mygo/ui"

// PinInputOptions 调整 PinInput。
type PinInputOptions struct {
	// Label 是那个隐藏输入的文案。
	Label string
}

// PinInput 是掩码数字格，圆点会弹出来。
func PinInput(value *string, length int, o PinInputOptions) ui.Element {
	if o.Label == "" {
		o.Label = "PIN"
	}
	return codeInput(o.Label, value, length, true, false)
}
