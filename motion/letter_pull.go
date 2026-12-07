package motion

import (
	s "github.com/egoist/mygo/style"

	"time"

	"github.com/egoist/mygo/ui"
)

// LetterPull drops the letters of text in from above, staggered.
func LetterPull(text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: LetterPull needs text")
	}
	gs, w, h := letters(text)
	drop, rm := c.Theme().Space(4), still()
	root := ui.Box()
	return root.Children(func() {
		e := ui.Box().Key(text).Style(s.Width(w), s.Height(h)).Role(ui.RoleText).Label(text)
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		start := ui.Local(e, "start", func() time.Time { return c.Now() })
		e.Draw(func(p *ui.Painter, r ui.Rect) {
			moving := false
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, g := range gs {
				k := float32(1)
				if !rm {
					el := p.Now().Sub(*start) - time.Duration(i)*30*time.Millisecond
					k = ui.EaseOut(min(max(float32(el)/float32(250*time.Millisecond), 0), 1))
				}
				moving = moving || k < 1
				if k == 0 {
					continue
				}
				g.span.Color = g.span.Color.Alpha(k)
				p.RichText(r.X+g.x, r.Y-(1-k)*drop, 0, g.span)
			}
			if moving {
				p.AnimationFrame()
			}
		})
	})
}
