package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var redraw = replay(450*time.Millisecond, ui.EaseOut)

// DrawCheck draws a check stroke each time run changes.
func DrawCheck(label string, run *ui.Signal[uint64]) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("motion: DrawCheck needs a label")
	}
	t := ui.Untrack(c.Theme)
	d, w := t.Space(12), t.Space(1)
	root := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.NoShrink(true)).Role(ui.RoleImage).Label(label)
	progress := awaitFrames(run, redraw)
	// run 是宿主递进来的信号，装配那一趟它可能已经数过几次：拿 ui.Watch 的零值 prev 比，
	// 宿主每重装配一轮就再响一声 Success。比上一趟只认真正又画了一遍。
	kit.WhenMoved(run.Get, func(v, _ uint64) {
		if v > 0 {
			sound.Play(sound.Success)
			kit.Log("DrawCheck", "drawn", "run", v)
		}
	})
	// Draw 不跟信号：effect 盯着进度，动一格就重画一格。
	ui.Effect(func() { _, _ = run.Get(), progress.Settled(); root.Repaint() })
	return root.Style(s.Radius(func() float32 {
		if run.Get() == 0 {
			return 0
		}
		return progress.Get()
	})).Draw(func(p *ui.Painter, r ui.Rect) {
		if run.Peek() == 0 {
			return
		}
		k := progress.Peek()
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-w)/2
		var ring, mark ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), w, t.Success.Mix(t.Border, 1-k))
		if k > 0 {
			mark.MoveTo(r.X+0.28*r.W, r.Y+0.52*r.H).LineTo(r.X+0.44*r.W, r.Y+0.68*r.H).LineTo(r.X+0.72*r.W, r.Y+0.36*r.H)
			p.StrokePath(mark.Trim(0, k), w, s.Palette.Success)
		}
	})
}
