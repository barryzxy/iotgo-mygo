package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// RenameDialogOptions 调整 RenameDialog。
type RenameDialogOptions struct {
	Label, Cancel, Save string
	// Submitted 在草稿落进宿主的 name 之后运行，只在提交那条路上：取消、Escape 与
	// 点蒙层都不碰它。装配一轮的视图盯不住它传进去的那枚 name 指针，所以要把
	// 重命名提交给某个库的宿主需要这个钩子。
	Submitted func()
	// Closed 在面板落下来时运行，提交与否都跑：把「对话框说的是哪一行」存着的宿主
	// 就在这里清掉那个目标，因为它的视图只装配一轮，永远注意不到标志翻了。
	Closed func()
}

// RenameDialog 编辑一个名字，选中它的词干。
func RenameDialog(title string, name *string, open *bool, o RenameDialogOptions) (root, send ui.Element) {
	if title == "" || name == nil || open == nil {
		panic(fmt.Sprintf("overlay: RenameDialog %q needs a name and open", title))
	}
	def(&o.Label, "Name")
	def(&o.Cancel, "Cancel")
	def(&o.Save, "Rename")
	return ask(asking{component: "RenameDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Save, rename: true, submitted: o.Submitted, closed: o.Closed}, name, open)
}
