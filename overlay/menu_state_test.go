package overlay

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// themedTrigger is a caller-built trigger with a visible area to click.
func themedTrigger() ui.Element {
	return ui.ButtonBase().Label("Theme").Style(style.Width(100), style.Height(32)).Children(func() {
		ui.Text("Theme")
	})
}

// TestMenuStateKeepsTheMenuOpenAcrossARebuild: open flags inside a Dynamic
// remount vanish on rebuild; a host-held MenuState keeps the menu up, and a
// pick still reaches the host.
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

// TestMenuStateSkipsStaleRows covers a host whose active row left the list: the
// menu ticks nothing rather than panicking on an index the list no longer has.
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
