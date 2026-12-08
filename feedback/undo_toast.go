package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoToastOptions tune an UndoToast.
type UndoToastOptions struct {
	// Undo labels the button; "Undo" when empty.
	Undo string
	// Close names the close button; "Close" when empty.
	Close string
	// For is how long it shows; 5 s when zero.
	For time.Duration
}

// UndoToast is a toast with Undo and a countdown ring.
func UndoToast(message string, open *ui.Signal[bool], o UndoToastOptions) (root, undo ui.Element) {
	c := ui.Current()
	if message == "" || open == nil || o.For < 0 {
		panic("feedback: UndoToast needs a message, open state and a positive For")
	}
	if o.Undo == "" {
		o.Undo = "Undo"
	}
	if o.Close == "" {
		o.Close = "Close"
	}
	if o.For == 0 {
		o.For = 5 * time.Second
	}
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Align(s.Start))
	root.Children(func() {
		ui.Show(open, func() {
			ends := ui.NewSignal(c.Now().Add(o.For))
			var cancel func()
			var tick func()
			tick = func() {
				if !c.Now().Before(ends.Get()) {
					open.Set(false)
					kit.Log("UndoToast", "expired")
					return
				}
				wait := ends.Get().Sub(c.Now())
				if wait > time.Second {
					wait = time.Second
				}
				if wait <= 0 {
					wait = time.Millisecond
				}
				cancel = c.After(wait, tick)
			}
			cancel = c.After(time.Second, tick)
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
			card := toastFace(ui.Row()).Style(s.Align(s.Center)).Role(ui.RoleStatus).Label(message).Key("toast")
			kit.Arrive(card, s.Transform{Y: t.Space(4)}, 0).Style(exitX(t.Space(10)))
			card.Children(func() {
				d, w := t.Space(5), t.Space(0.5)
				ui.Box().Style(s.Width(d), s.Height(d), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
					// Draw 不跟信号：ends 只在挂载那刻定下，这里 Peek 一次，进度由钟面算出来。
					left := float32(max(ends.Peek().Sub(p.Now()), 0)) / float32(o.For)
					if left > 0 {
						// 到期靠定时器每秒醒一次，环却要一路缩，所以自己索要下一帧。
						p.RepaintNext()
					}
					cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
					var ring, arc ui.Path
					p.StrokePath(ring.Circle(cx, cy, rad), w, s.Palette.Border)
					p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, left), w, s.Palette.Accent) })
				})
				ui.Text(message).Style(s.Grow(1))
				undo = button(o.Undo, false)
				kit.Click(undo, sound.Tap, func() {
					open.Set(false)
					kit.Log("UndoToast", "undone")
				})
				kit.Click(closer(o.Close), sound.Close, func() {
					open.Set(false)
					kit.Log("UndoToast", "closed")
				})
			})
		})
	})
	return root, undo
}
