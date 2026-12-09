package overlay

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// themedTrigger 是a caller-built trigger with a visible area to click。
func themedTrigger() ui.Element {
	return ui.ButtonBase().Label("Theme").Style(style.Width(100), style.Height(32)).Children(func() {
		ui.Text("Theme")
	})
}

// 说明：TestMenuStateKeepsTheMenuOpenAcrossARebuild: open flags inside a Dynamic。
// remount vanish on rebuild; a host-held MenuState keeps 菜单 up, and a。
// pick still reaches 宿主。
func TestMenuStateKeepsTheMenuOpenAcrossARebuild(t *testing.T) {
	list := []MenuItem{{Label: "System"}, {Label: "Light"}, {Label: "Dark"}}
	gen := ui.NewSignal(0)
	var st MenuState
	picked := -1
	tt := ui.NewTester(func() {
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

// 说明：TestMenuStateSkipsStaleRows covers a host whose active row left the list: the。
// 菜单 ticks nothing 而非 than panicking on an 索引 the 列表 no longer has。
func TestMenuStateSkipsStaleRows(t *testing.T) {
	var st MenuState
	tt := ui.NewTester(func() {
		st.Menu(themedTrigger(), "Theme", []MenuItem{{Label: "System"}}, 4, nil)
	}, 400, 300)
	click(t, tt, "Theme")
	settles(t, tt, "theme menu")
	if !tt.HasText("System") || st.Open() == false {
		t.Fatalf("menu %q, open %v", tt.Texts(), st.Open())
	}
}
