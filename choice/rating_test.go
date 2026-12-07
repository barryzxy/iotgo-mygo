package choice

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRatingDelegatesToStarRating(t *testing.T) {
	v := 0
	var r ui.Rect
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			r = Rating("Quality", &v, RatingOptions{}).LayoutBounds()
		})
	}, 300, 120)
	tt.Frame()
	star := r.W / 5
	tt.ClickAt(r.X+star*3.5, r.Y+r.H/2)
	if v != 4 {
		t.Fatalf("click on the fourth star gave %d", v)
	}
	settles(t, tt, "Rating bounce")
}
