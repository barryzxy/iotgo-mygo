package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProgressiveBlur(t *testing.T) {
	tt := uitest.Open(t, func() {
		ProgressiveBlur(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(120), s.Background(s.Palette.Accent)).Label("media")
		}, func() {
			ui.Text("Caption")
		}, ProgressiveBlurOptions{})
	}, 260, 160)
	tt.Frame()
	if _, ok := tt.Find("media"); !ok {
		t.Error("media did not render under the scrim")
	}
	if _, ok := tt.Find("Caption"); !ok {
		t.Error("overlay caption did not render")
	}
	quiet(t, tt)

}

func TestProgressiveBlurDirections(t *testing.T) {
	// Each edge variant must build and paint without a panic or a nil overlay.
	for _, d := range []BlurDirection{BlurTop, BlurBottom, BlurLeft, BlurRight} {
		dir := d
		tt := uitest.Open(t, func() {
			ProgressiveBlur(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(90), s.Background(s.Palette.Surface))
			}, nil, ProgressiveBlurOptions{Direction: dir, Layers: 3})
		}, 220, 120)
		tt.Frame()
		quiet(t, tt)
	}
}
