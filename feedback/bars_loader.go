package feedback

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BarsLoader is equalizer bars rising and falling.
func BarsLoader(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: BarsLoader needs a label")
	}
	t := ui.Untrack(c.Theme)
	w := t.Space(1)
	return ui.Box().Style(style.Width(w*9), style.Height(t.Space(6))).Style(style.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		s := float64(p.Now().UnixMilli()) / 1000
		for i := range 5 {
			k := float32(0.3 + 0.7*(0.5+0.5*math.Sin(s*2*math.Pi*(0.9+0.23*float64(i))+float64(i))))
			h := r.H * k
			p.Fill(ui.Rect{X: r.X + float32(i)*w*2, Y: r.Y + r.H - h, W: w, H: h}, style.Palette.Accent, w/2)
		}
	})
}
