package layout

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A body taller than MaxHeight gets a toggle that expands it in place.
func TestSpoilerExpands(t *testing.T) {
	open := false
	tt := uitest.Open(t, func() {
		Spoiler(SpoilerOptions{Expanded: &open, MaxHeight: 40}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(300))
		})
	}, 300, 400)
	settles(t, tt, "Spoiler measure")
	find(t, tt, "Show more")
	tt.Advance(time.Second / 5)
	if err := tt.Click("Show more"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Error("click did not expand")
	}
	settles(t, tt, "Spoiler open")
	find(t, tt, "Show less")
	quiet(t, tt)
}

// Content that fits shows whole, so no control appears.
func TestSpoilerFits(t *testing.T) {
	tt := uitest.Open(t, func() {
		Spoiler(SpoilerOptions{MaxHeight: 200}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(40))
		})
	}, 300, 400)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Show more"); ok {
		t.Error("fitting content should not show a toggle")
	}
	quiet(t, tt)
}
