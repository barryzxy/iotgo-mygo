package navigation

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

var fan = []NavItem{{Label: "Edit", Icon: "pencil"}, {Label: "Copy", Icon: "copy"}, {Label: "Fav", Icon: "star"}}

func TestRadialMenu(t *testing.T) {
	picked := -1
	tt := uitest.Open(t, func() {
		RadialMenu(fan, RadialMenuOptions{OnPick: func(i int) { picked = i }})
	}, 400, 400)
	settles(t, tt, "RadialMenu")
	// 折叠：只有扳机存在，没有工具标签泄漏。
	if _, ok := tt.Find("Copy"); ok {
		t.Fatal("tools dealt while folded")
	}
	click(t, tt, "Tool fan")
	settles(t, tt, "open")
	find(t, tt, "Edit")
	find(t, tt, "Copy")
	find(t, tt, "Fav")
	// 选择“复制”会对其进行标记并将扇子折叠起来。
	click(t, tt, "Copy")
	settles(t, tt, "pick")
	if picked != 1 {
		t.Errorf("OnPick got %d, want 1", picked)
	}
	if _, ok := tt.Find("Copy"); ok {
		t.Fatal("fan stayed open after pick")
	}
	// 重新打开可保持风扇可用并选择不同的工具。
	click(t, tt, "Tool fan")
	settles(t, tt, "reopen")
	click(t, tt, "Edit")
	settles(t, tt, "pick again")
	if picked != 0 {
		t.Errorf("OnPick got %d, want 0", picked)
	}
}

func TestRadialMenuReduceMotion(t *testing.T) {
	tt := uitest.Open(t, func() { RadialMenu(fan, RadialMenuOptions{}) }, 400, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settles(t, tt, "still")
	if _, ok := tt.Find("Copy"); ok {
		t.Fatal("tools dealt while folded")
	}
	click(t, tt, "Tool fan")
	settles(t, tt, "still open")
	find(t, tt, "Copy")
}

func TestRadialMenuGuards(t *testing.T) {
	panics(t, "too few", func() {
		render(func() { RadialMenu([]NavItem{{Label: "A", Icon: "copy"}}, RadialMenuOptions{}) })
	})
	panics(t, "too many", func() {
		many := make([]NavItem, 7)
		for i := range many {
			many[i] = NavItem{Label: string(rune('A' + i)), Icon: "copy"}
		}
		render(func() { RadialMenu(many, RadialMenuOptions{}) })
	})
	panics(t, "blank label", func() {
		render(func() {
			RadialMenu([]NavItem{{Icon: "copy"}, {Label: "B", Icon: "star"}}, RadialMenuOptions{})
		})
	})
	panics(t, "bad icon", func() {
		render(func() {
			RadialMenu([]NavItem{{Label: "A", Icon: "nope"}, {Label: "B", Icon: "copy"}}, RadialMenuOptions{})
		})
	})
}
