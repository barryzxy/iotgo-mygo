package input

import "github.com/egoist/mygo/ui"

// CommandInput 敲斜杠唤出命令列表，并把选中的一项插进去。
func CommandInput(label string, value *string, commands []string) ui.Element {
	return triggerInput(label, value, commands, '/', "CommandInput")
}
