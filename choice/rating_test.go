package choice

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRatingDelegatesToStarRating(t *testing.T) {
	v := 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			Rating("Quality", &v, RatingOptions{})
		})
	}, 300, 120)
	tt.Frame()
	r, ok := tt.Find("Quality")
	if !ok {
		t.Fatal("rating missing")
	}
	star := r.W / 5
	clickAt(tt, r.X+star*3.5, r.Y+r.H/2)
	if v != 4 {
		t.Fatalf("click on the fourth star gave %d", v)
	}
	settles(t, tt, "Rating bounce")
	quiet(t, tt)
}
