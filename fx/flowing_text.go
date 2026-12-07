package fx

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// FlowingText fills text with gradient stops that keep moving.
func FlowingText(text string) ui.Element {
	s := headline(text)

	e := filled(s)
	start := mounted()
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		o := shader.Options{Uniforms: map[string]any{"A": style.Palette.Accent, "B": style.Palette.Success, "Shift": phase(p, start, 4*time.Second), "Flow": 1}}
		paint.Fill(p, r, o, func() { p.RichText(r.X, r.Y, 0, s) })
	})
}
