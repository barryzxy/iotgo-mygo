package motion

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProgressiveBlur(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ProgressiveBlur(c, func() {
			ui.Box(c).FillWidth().Height(120).Background(c.Theme().Accent).Label("media")
		}, func() {
			ui.Text(c, "Caption")
		}, ProgressiveBlurOptions{})
	}, 260, 160)
	tt.Frame()
	if _, ok := tt.Find("media"); !ok {
		t.Error("media did not render under the scrim")
	}
	if _, ok := tt.Find("Caption"); !ok {
		t.Error("overlay caption did not render")
	}
}

func TestProgressiveBlurDirections(t *testing.T) {
	// Each edge variant must build and paint without a panic or a nil overlay.
	for _, d := range []BlurDirection{BlurTop, BlurBottom, BlurLeft, BlurRight} {
		dir := d
		tt := ui.NewTester(func(c *ui.Context) {
			ProgressiveBlur(c, func() {
				ui.Box(c).FillWidth().Height(90).Background(c.Theme().Surface)
			}, nil, ProgressiveBlurOptions{Direction: dir, Layers: 3})
		}, 220, 120)
		tt.Frame()
	}
}
