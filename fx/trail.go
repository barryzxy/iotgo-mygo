package fx

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// // 标记是光标所在的位置和时间。这是在……下的一次点击
// // 另一个名称 — 轨迹与点击效果的形状保持一致
// // — 因此它是一个别名，并且淡出可以修剪任一列表。
type mark = tap

// 当指针在内容上移动时，轨迹会留下逐渐消失的点。
func Trail(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	const life, most = 600 * time.Millisecond, 32
	// 1.0 没有可每帧询问的指针位置：OnPointerMove 报的才是「指针此刻在框内的哪儿」。列表是
	// 切片，所以用 NewSignalFunc；handler 写完自己 Repaint，按寿命裁剪留给 Draw 逐帧做。
	marks := ui.NewSignalFunc[[]mark](nil, nil)
	last := ui.NewSignal(ui.Point{X: -1, Y: -1})
	record := func(x, y float32) {
		if c.Preferences().ReduceMotion {
			return
		}
		at := ui.Point{X: x, Y: y}
		if at == last.Peek() {
			return
		}
		last.Set(at)
		now := c.Now()
		next := append(slices.Clone(fading(marks.Peek(), now, life)), mark{x, y, now})
		if n := len(next); n > most {
			next = next[n-most:]
		}
		marks.Set(next)
	}
	face := root.Children(content).DrawOver(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		shown := fading(marks.Peek(), p.Now(), life)
		for _, m := range shown {
			f := 1 - float32(p.Now().Sub(m.at))/float32(life)
			var dot ui.Path
			p.FillPath(dot.Circle(r.X+m.x, r.Y+m.y, t.Space(1.5)*f), s.Palette.Accent.Alpha(0.5*f))
		}
		// 还有点没淡出去就得有下一帧；空了就不索要，静止的视图不空转。
		if len(shown) > 0 {
			p.AnimationFrame()
		}
	}))
	face.OnPointerMove(func(x, y float32) {
		record(x, y)
		face.Repaint()
	})
	return face
}
