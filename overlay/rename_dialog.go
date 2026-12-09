package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// RenameDialogOptions 调整 RenameDialog。
type RenameDialogOptions struct {
	Label, Cancel, Save string
	// Submitted runs when the draft landed in 宿主's name, on the。
	// 提交 path alone: 取消, Escape and the dim leave it 不动. A。
	// 视图 装配 once cannot watch the name 指针 it passed in, so a。
	// 宿主 that 提交 the 重命名 to a 库 needs this 钩子。
	Submitted func()
	// Closed runs when 面板 came down, submitted or not: a host that。
	// keeps which row 对话框 is about clears that target here, since。
	// its 视图 is 装配 once and would never notice the 标志 翻转。
	Closed func()
}

// RenameDialog 编辑a name, its stem selected。
func RenameDialog(title string, name *string, open *bool, o RenameDialogOptions) (root, send ui.Element) {
	if title == "" || name == nil || open == nil {
		panic(fmt.Sprintf("overlay: RenameDialog %q needs a name and open", title))
	}
	def(&o.Label, "Name")
	def(&o.Cancel, "Cancel")
	def(&o.Save, "Rename")
	return ask(asking{component: "RenameDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Save, rename: true, submitted: o.Submitted, closed: o.Closed}, name, open)
}
