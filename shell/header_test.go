package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 回归：头部与侧栏工具条的间距原先直接问 chrome.space，而它们画在 DynamicOn/
// Show 的体内——那里的读不会跟，dev 日志报成「reads a signal outside any
// binding ... it reads it once, as the component is made」。两处都改取装配轮
// 的 bodyTheme 之后，一帧造下来不该再有 untracked 读。
func TestHeaderAsksNoReadThatNeverFollows(t *testing.T) {
	// 无侧栏的普通窗口：头部右侧那一行（HeaderActions）是报红的那条路径。
	plain := WindowOptions{HeaderActions: func() { ui.Text("Action") }}.frame()
	tt := ui.NewTester(plain.view, 760, 560)
	tt.Frame()
	quiet(t, tt)

	// 有侧栏的窗口：SideToolbar 的内衬走 Show 的分支体，是另一条路径。
	side, _ := fixture(SidebarOptions{SideToolbar: func() { ui.Text("Tools") }})
	tt = ui.NewTester(side.view, 820, 600)
	tt.Frame()
	quiet(t, tt)
}
