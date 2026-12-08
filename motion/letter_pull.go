package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LetterPull drops the letters of text in from above, staggered.
func LetterPull(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: LetterPull needs text")
	}
	gs, w, h := letters(text)
	drop := ui.Untrack(c.Theme).Space(4)
	// 起跑时刻只在第一帧问一次，之后逐帧自绘：它是绘制内部的时钟，不必修信号。
	var start time.Time
	return ui.Box().Children(func() {
		ui.Box().Key(text).Style(s.Width(w), s.Height(h)).Role(ui.RoleText).Label(text).Draw(func(p *ui.Painter, r ui.Rect) {
			if prefersStill() {
				for _, g := range gs {
					p.RichText(r.X+g.x, r.Y, 0, g.span)
				}
				return
			}
			if start.IsZero() {
				start = p.Now()
				p.AnimationFrame()
				return
			}
			moving := false
			drew := false
			for i, g := range gs {
				el := p.Now().Sub(start) - time.Duration(i)*30*time.Millisecond
				if el <= 0 {
					continue
				}
				drew = true
				k := ui.EaseOut(min(max(float32(el)/float32(250*time.Millisecond), 0), 1))
				moving = moving || k < 1
				span := g.span
				span.Style = s.Of(span.Style, s.Opacity(k))
				p.RichText(r.X+g.x, r.Y-(1-k)*drop, 0, span)
			}
			if drew && moving {
				p.AnimationFrame()
			}
		})
	})
}
