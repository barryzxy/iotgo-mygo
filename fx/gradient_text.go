package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// GradientText fills text from accent to success; it rises in.
func GradientText(text string) ui.Element {
	c := ui.Current()
	s := headline(text)
	t := c.Theme()
	o := shader.Options{Uniforms: map[string]any{"A": style.Palette.Accent, "B": style.Palette.Success}}
	e := filled(s).Draw(func(p *ui.Painter, r ui.Rect) {
		paint.Fill(p, r, o, func() { p.RichText(r.X, r.Y, 0, s) })
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(e, style.Transform{Y: t.Space(2)}, 0)
}
