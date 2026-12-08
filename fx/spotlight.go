package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spotlight casts a soft light following the pointer.
func Spotlight(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	light := follow(root)
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		x, y, a := light.move(p)
		if a > 0 {
			glow(p, r.X+x, r.Y+y, t.Space(30), s.Palette.Accent, 0.4*a)
		}
	})).Children(content)
}
