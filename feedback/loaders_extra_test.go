package feedback

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPixelAndBlocksLoaders(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Gap(12)).Children(func() {
			PixelLoader("Pixel")
			BlocksLoader("Blocks")
			MorphLoader("Morph")
		})
	}, 200, 80)
	for _, s := range []string{"Pixel", "Blocks", "Morph"} {
		find(t, tt, s)
	}
	// A loader that never repaints is a frozen box, so compare two frames.
	before := append(tt.Image().Pix[:0:0], tt.Image().Pix...)
	tt.Advance(170 * time.Millisecond)
	if string(before) == string(tt.Image().Pix) {
		t.Error("pixel/blocks loaders did not animate")
	}
	panics(t, "empty labels", func() {
		render(func() { PixelLoader("") })
	})
	panics(t, "empty blocks", func() {
		render(func() { BlocksLoader("") })
	})
	panics(t, "empty morph", func() {
		render(func() { MorphLoader("") })
	})
}
