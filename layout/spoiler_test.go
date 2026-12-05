package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A body taller than MaxHeight gets a toggle that expands it in place.
func TestSpoilerExpands(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		Spoiler(c, SpoilerOptions{Expanded: &open, MaxHeight: 40}, func() {
			ui.Box(c).FillWidth().Height(300)
		})
	}, 300, 400)
	find(t, tt, "Show more")
	if err := tt.Click("Show more"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Error("click did not expand")
	}
	settles(t, tt, "Spoiler open")
	find(t, tt, "Show less")
}

// Content that fits shows whole, so no control appears.
func TestSpoilerFits(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		Spoiler(c, SpoilerOptions{MaxHeight: 200}, func() {
			ui.Box(c).FillWidth().Height(40)
		})
	}, 300, 400)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Show more"); ok {
		t.Error("fitting content should not show a toggle")
	}
}
