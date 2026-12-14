package overlay

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// themedTrigger 是调用方自己构建的触发钮，带着一块看得见的可点区域。
func themedTrigger() ui.Element {
	return ui.ButtonBase().Label("Theme").Style(style.Width(100), style.Height(32)).Children(func() {
		ui.Text("Theme")
	})
}

// TestMenuStateKeepsTheMenuOpenAcrossARebuild：开合标志若写在 Dynamic 的重挂里，
// 会在重画时消失；由宿主拿着的 MenuState 能把菜单留住，而点中
// 的那一项照样送得到宿主。
func TestMenuStateKeepsTheMenuOpenAcrossARebuild(t *testing.T) {
	list := []MenuItem{{Label: "System"}, {Label: "Light"}, {Label: "Dark"}}
	gen := ui.NewSignal(0)
	var st MenuState
	picked := -1
	tt := newView(t, func() {
		ui.DynamicOn(gen.Get, func(int) {
			st.Menu(themedTrigger(), "Theme", list, 2, func(i int) { picked = i })
		})
	}, 500, 400)
	click(t, tt, "Theme")
	settles(t, tt, "theme menu")
	if !tt.HasText("Dark") {
		t.Fatalf("the menu did not open: %q", tt.Texts())
	}
	gen.Set(gen.Peek() + 1)
	settles(t, tt, "rebuild under the menu")
	if !st.Open() || !tt.HasText("Dark") || !tt.HasText("Light") {
		t.Fatalf("the menu went with the rebuild: open %v, %q", st.Open(), tt.Texts())
	}
	click(t, tt, "Light")
	tt.Frame()
	if picked != 1 || st.Open() {
		t.Fatalf("pick %d, open %v", picked, st.Open())
	}
	gen.Set(gen.Peek() + 1)
	settles(t, tt, "rebuild after the pick")
	if tt.HasText("Light") || st.Open() {
		t.Fatalf("the menu came back by itself: open %v, %q", st.Open(), tt.Texts())
	}
}

// TestMenuStateSkipsStaleRows 盖的是打勾行已经离开列表的那种宿主：菜单什么都不
// 打勾，而不是拿一个列表已经没有的下标去 panic。
func TestMenuStateSkipsStaleRows(t *testing.T) {
	var st MenuState
	tt := newView(t, func() {
		st.Menu(themedTrigger(), "Theme", []MenuItem{{Label: "System"}}, 4, nil)
	}, 400, 300)
	click(t, tt, "Theme")
	settles(t, tt, "theme menu")
	if !tt.HasText("System") || st.Open() == false {
		t.Fatalf("menu %q, open %v", tt.Texts(), st.Open())
	}
}
