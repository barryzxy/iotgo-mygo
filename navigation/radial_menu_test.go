package navigation

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var fan = []NavItem{{Label: "Edit", Icon: "pencil"}, {Label: "Copy", Icon: "copy"}, {Label: "Fav", Icon: "star"}}

func TestRadialMenu(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func(c *ui.Context) {
		RadialMenu(c, fan, RadialMenuOptions{OnPick: func(i int) { picked = i }})
	}, 400, 400)
	settles(t, tt, "RadialMenu")
	// Folded: only the trigger exists, no tool labels leak out.
	if _, ok := tt.Find("Copy"); ok {
		t.Fatal("tools dealt while folded")
	}
	click(t, tt, "Tool fan")
	settles(t, tt, "open")
	find(t, tt, "Edit")
	find(t, tt, "Copy")
	find(t, tt, "Fav")
	// Picking Copy marks it and folds the fan away.
	click(t, tt, "Copy")
	settles(t, tt, "pick")
	if picked != 1 {
		t.Errorf("OnPick got %d, want 1", picked)
	}
	if _, ok := tt.Find("Copy"); ok {
		t.Fatal("fan stayed open after pick")
	}
	// Reopening keeps the fan usable and picks a different tool.
	click(t, tt, "Tool fan")
	settles(t, tt, "reopen")
	click(t, tt, "Edit")
	settles(t, tt, "pick again")
	if picked != 0 {
		t.Errorf("OnPick got %d, want 0", picked)
	}
}

func TestRadialMenuReduceMotion(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) { RadialMenu(c, fan, RadialMenuOptions{}) }, 400, 400)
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
		render(func(c *ui.Context) { RadialMenu(c, []NavItem{{Label: "A", Icon: "copy"}}, RadialMenuOptions{}) })
	})
	panics(t, "too many", func() {
		many := make([]NavItem, 7)
		for i := range many {
			many[i] = NavItem{Label: string(rune('A' + i)), Icon: "copy"}
		}
		render(func(c *ui.Context) { RadialMenu(c, many, RadialMenuOptions{}) })
	})
	panics(t, "blank label", func() {
		render(func(c *ui.Context) {
			RadialMenu(c, []NavItem{{Icon: "copy"}, {Label: "B", Icon: "star"}}, RadialMenuOptions{})
		})
	})
	panics(t, "bad icon", func() {
		render(func(c *ui.Context) {
			RadialMenu(c, []NavItem{{Label: "A", Icon: "nope"}, {Label: "B", Icon: "copy"}}, RadialMenuOptions{})
		})
	})
}
