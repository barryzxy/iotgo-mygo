package data

import (
	"fmt"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestTreeKeysFold 检查左右键折叠光标所在的目录行：滚到下面不必再摸箭头，
// 键盘也能收放，与点箭头报的是同一个 Folded。叶子行不认识这两个键，
// 键要还给列表——本件只接「折叠还没成」的那一下。
func TestTreeKeysFold(t *testing.T) {
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true, Count: 2, ShowCount: true, Children: []Item{
			{Key: "n1", Name: "502"},
			{Key: "n2", Name: "802"},
		}},
		// 关着的目录：子行本帧没带，靠 Kids 仍显示箭头，折叠要等宿主补。
		{Key: "f2", Name: "Drives", Folder: true, Kids: true, Count: 3, ShowCount: true},
	}
	open := ui.NewSet[string]("f1")
	chosen := ""
	var folded []string
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Folded: func(key string, on bool) { folded = append(folded, fmt.Sprintf("%s=%t", key, on)) },
		})
	}, 400, 400)
	if !tt.HasText("502") {
		t.Fatalf("the open folder does not show its rows: %q", tt.Texts())
	}
	// 关着的目录欠读者一行数字：除此之外只能摊开才知道里面有几份。
	if !tt.HasText("3") {
		t.Errorf("the shut folder says nothing about its rows: %q", tt.Texts())
	}
	// 光标先落在叶子上，再上一行回到目录：折叠只认光标所在的那一行。
	click(t, tt, "502")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if chosen != "f1" {
		t.Fatalf("KeyUp left the cursor on %q, want the folder", chosen)
	}
	before := baseline()
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if open.Has("f1") {
		t.Error("Left did not fold the folder the cursor is on")
	}
	if tt.HasText("502") {
		t.Error("the folded folder still shows its rows")
	}
	if len(folded) != 1 || folded[0] != "f1=false" {
		t.Errorf("folding reported %q, want f1=false", folded)
	}
	cues(t, before, sound.Toggle)
	// 光标没被折叠挪走：折上之后 Right 就该把它摊回来。
	if chosen != "f1" {
		t.Errorf("folding moved the cursor to %q, want it on the folder", chosen)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !open.Has("f1") || !tt.HasText("502") {
		t.Fatalf("Right did not open the folder again: %q", tt.Texts())
	}
	if len(folded) != 2 || folded[1] != "f1=true" {
		t.Errorf("opening reported %q, want f1=true", folded[1:])
	}
	// 已经开着的目录再按 Right 不重复折叠：那一下该归光标，不归折叠。
	folded = nil
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if len(folded) != 0 {
		t.Errorf("Right on an open folder reported %q, want nothing", folded)
	}
	// 叶子行不认识这两个键：按在叶子上不能把父目录折掉。
	click(t, tt, "802")
	tt.Frame()
	folded = nil
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if len(folded) != 0 || !open.Has("f1") {
		t.Errorf("the leaf's arrows folded something: %q, open %v", folded, open.PeekHas("f1"))
	}
	quiet(t, tt)
}
