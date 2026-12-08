package marketing

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// circle is a round path centered on cx, cy.
func circle(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// rating draws five stars filled to score of 5.
func rating(score float64, size float32) {
	ui.Row().Style(style.Gap(size*0.15), style.NoShrink(true)).Children(func() {
		for i := range 5 {
			fill := float32(max(0, min(1, score-float64(i))))
			ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(star(r), style.Palette.TextMuted.Alpha(0.25))
				if fill > 0 {
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, 0, func() { p.FillPath(star(r), style.Palette.Warning) })
				}
			})
		}
	})
}
