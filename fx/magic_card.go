package fx

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagicCard is a card whose glow follows the pointer.
func MagicCard(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: MagicCard needs content")
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Padding(t.Space(4)), s.Overflow(s.Clip))
	light := follow(root)
	// 悬停不再是每帧轮询的 Hovered()：over 是个信号，动画色的 compute 读它就跟着走。
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
		return t.Border.Mix(t.Accent, unit(light.over.Get())*0.6)
	}, ui.Smooth).Get))
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		x, y, a := light.move(p)
		if a > 0 {
			glow(p, r.X+x, r.Y+y, t.Space(24), s.Palette.Accent, 0.3*a)
		}
	})).Children(content)
}
