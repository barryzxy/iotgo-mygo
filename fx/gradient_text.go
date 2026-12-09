package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// GradientText 将文本从强调色填充为成功色；文本逐渐显现。
func GradientText(text string) ui.Element {
	c := ui.Current()
	s := headline(text)
	t := ui.Untrack(c.Theme)
	o := shader.Options{Uniforms: map[string]any{"A": style.Palette.Accent, "B": style.Palette.Success}}
	e := filled(s).Draw(func(p *ui.Painter, r ui.Rect) {
		paint.Fill(p, r, o, func() { p.RichText(r.X, r.Y, 0, s) })
	})
	return kit.Arrive(e, style.Transform{Y: t.Space(2)}, 0)
}
