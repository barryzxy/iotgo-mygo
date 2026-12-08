package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var rippleFrames = []ui.Keyframe{{At: 0, Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// RippleButton grows a ripple from the press point.
func RippleButton(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	x := ui.NewSignal(float32(0))
	y := ui.NewSignal(float32(0))
	ripple := ui.Keyframes(rippleFrames)

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	bounds := root.LayoutBounds()
	kit.Settle(root, []float32{bounds.W, bounds.H}, func() []float32 {
		b := root.LayoutBounds()
		return []float32{b.W, b.H}
	})
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			x.Set(ev.X)
			y.Set(ev.Y)
		}
	})
	root.OnClick(func() {
		b := root.LayoutBounds()
		if x.Peek() == 0 && y.Peek() == 0 {
			x.Set(b.W / 2)
			y.Set(b.H / 2)
		}
		ripple.Play(rippleFrames)
		sound.Play(sound.Tap)
	})
	root.Draw(kit.Inside(t.Radius, func(painter *ui.Painter, r ui.Rect) {
		p := ripple.Get()
		if p >= 1 {
			return
		}
		radius := max(r.W, r.H) * p
		circle := (&ui.Path{}).Circle(r.X+x.Get(), r.Y+y.Get(), radius)
		painter.FillPath(circle, s.Palette.Accent.Alpha(0.25*(1-p)))
	}))
	return root.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
