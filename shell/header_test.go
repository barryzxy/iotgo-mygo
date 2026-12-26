package shell

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 回归：头部与侧栏工具条的间距原先直接问 chrome.space，而它们画在 DynamicOn/
// Show 的体内——那里的读不会跟，dev 日志报成「reads a signal outside any
// binding ... it reads it once, as the component is made」。两处都改取装配轮
// 的 bodyTheme 之后，一帧造下来不该再有 untracked 读。
func TestHeaderAsksNoReadThatNeverFollows(t *testing.T) {
	// 无侧栏的普通窗口：头部右侧那一行（HeaderActions）是报红的那条路径。
	plain := WindowOptions{HeaderActions: func() { ui.Text("Action") }}.frame()
	tt := uitest.Open(t, plain.view, 760, 560)
	tt.Frame()
	quiet(t, tt)

	// 有侧栏的窗口：SideToolbar 的内衬走 Show 的分支体，是另一条路径。
	side, _ := fixture(SidebarOptions{SideToolbar: func() { ui.Text("Tools") }})
	tt = uitest.Open(t, side.view, 820, 600)
	tt.Frame()
	quiet(t, tt)
}

// 侧栏壳的顶栏尾部：宿主把「谁登录了」「再开一扇窗」那几颗交给 HeaderActions，它就得
// 真的画在标题行之后——贴住头部右端而不是挤在标题左边，也不许压上自绘的那三颗标题
// 栏按钮。普通窗口那条路已有用例盖着，这里是侧栏壳的另一条分支。
func TestSidebarHeaderActionsSitAtTheHeaderEnd(t *testing.T) {
	// CaptionRoom 要问 ui.Current，得在视图里读；非 Windows 上它报 0，
	// 而头部仍要为原生按钮让出至少 8，所以取两个数的较大。
	var room float32
	f, _ := fixture(SidebarOptions{
		ContentTitle:  func() { ui.Text("Title") },
		HeaderActions: func() { ui.Text("SignIn") },
	})
	tt := uitest.Open(t, func() {
		room = max(CaptionRoom(), 8)
		f.view()
	}, 1180, 780)
	tt.Frame()
	still(tt)
	title, ok := tt.Find("Title")
	if !ok {
		t.Fatalf("title missing: %q", tt.Texts())
	}
	trail, ok := tt.Find("SignIn")
	if !ok {
		t.Fatalf("the sidebar header draws no trailing actions: %q", tt.Texts())
	}
	if trail.X <= title.X {
		t.Errorf("trailing x %v sits at or left of the title x %v", trail.X, title.X)
	}
	if gap := 1180 - (trail.X + trail.W); gap < room-1 || gap > room+1 {
		t.Errorf("trailing row ends %v short of the edge, want it on the caption room %v", gap, room)
	}
	quiet(t, tt)
}
