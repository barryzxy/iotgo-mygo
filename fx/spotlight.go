package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 聚光灯会随着指针投射出柔和的光线。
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
