package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// PromptDialogOptions 调整 PromptDialog。
type PromptDialogOptions struct {
	Label, Cancel, Submit string
	// Submitted 在值落进宿主的指针之后运行，只在提交那条路上——
	// 它就是 RenameDialog 给那种宿主备着的同一个钩子：它的视图
	// 只装配一轮，再也不会重读那枚指针。
	Submitted func()
	// Closed 在面板落下来时运行，提交与否都跑——它也是 RenameDialog 给那种
	// 宿主备的同一个清理钩子：那类宿主把一个目标与 open 标志并存着，
	// 而关层那一步写的是那个标志。
	Closed func()
}

// PromptDialog 索要一行输入；value 只在提交时才变。
func PromptDialog(title string, value *string, open *bool, o PromptDialogOptions) (root, send ui.Element) {
	if title == "" || value == nil || open == nil {
		panic(fmt.Sprintf("overlay: PromptDialog %q needs a value and open", title))
	}
	def(&o.Label, title)
	def(&o.Cancel, "Cancel")
	def(&o.Submit, "Submit")
	return ask(asking{component: "PromptDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Submit, submitted: o.Submitted, closed: o.Closed}, value, open)
}
