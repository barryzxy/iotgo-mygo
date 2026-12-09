package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// PromptDialogOptions 调整 PromptDialog。
type PromptDialogOptions struct {
	Label, Cancel, Submit string
	// Submitted runs when the value landed in 宿主's pointer, on the。
	// 提交 path alone — the same 钩子 RenameDialog offers a 宿主 whose。
	// view 是assembled once and never re-reads that pointer。
	Submitted func()
	// Closed runs when 面板 came down, submitted or not — the same。
	// 清理 钩子 RenameDialog offers a 宿主 that 保持 a target 旁侧。
	// the open 标志。
	Closed func()
}

// PromptDialog 请求for one line; value changes only on submit。
func PromptDialog(title string, value *string, open *bool, o PromptDialogOptions) (root, send ui.Element) {
	if title == "" || value == nil || open == nil {
		panic(fmt.Sprintf("overlay: PromptDialog %q needs a value and open", title))
	}
	def(&o.Label, title)
	def(&o.Cancel, "Cancel")
	def(&o.Submit, "Submit")
	return ask(asking{component: "PromptDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Submit, submitted: o.Submitted, closed: o.Closed}, value, open)
}
