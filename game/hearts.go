package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartsOptions word the row; Label takes lives and max.
type HeartsOptions struct{ Label string }

// Hearts shows lives; a lost heart breaks apart.
func Hearts(lives, most int, o HeartsOptions) ui.Element {
	c := ui.Current()
	if most < 1 || most > 20 || lives < 0 || lives > most {
		panic(fmt.Sprintf("game: Hearts needs 1 to 20 hearts and 0 <= lives <= max, got %d of %d", lives, most))
	}
	def(&o.Label, "%d of %d lives")
	t := ui.Untrack(c.Theme)
	size := t.Space(9)
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleMeter).Label(fmt.Sprintf(o.Label, lives, most))
	// 首帧必须静止：入场与碎裂都要等这一拍之后才开演，
	// 否则组件刚造出来就把动画半截吞了。
	settled := ui.NewSignal(false)
	ui.Effect(func() {
		if settled.Get() {
			return
		}
		ui.OnCleanup(c.After(51*time.Millisecond, func() { settled.Set(true) }))
	})
	root.Children(func() {
		ui.DynamicOn(settled.Get, func(live bool) {
			for i := range most {
				alive := i < lives
				h := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Key([2]int{i, int(unit(alive))})
				if alive {
					if live {
						kit.Arrive(h, s.Transform{Scale: 0.3}, 0)
					}
					h.Draw(func(p *ui.Painter, r ui.Rect) {
						b := body(r)
						p.FillPath(heart(b), s.Palette.Danger)
						p.FillPath(ring(b.X+b.W*0.32, b.Y+b.H*0.32, b.W*0.08), s.Palette.Background.Alpha(0.5))
					})
					continue
				}
				// 碎裂只演一次：这一支由 settled 重建，动画就在此刻开播。
				var split *ui.Animated
				if live {
					split = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
					// 画布读动画值取位移与透明度，值一动就请一帧。
					ui.Effect(func() { split.Get(); h.Repaint() })
				}
				h.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					b := body(r)
					p.StrokePath(heart(b), t.Space(0.375), s.Palette.TextMuted.Alpha(0.5))
					gone := float32(1)
					if split != nil {
						gone = split.Peek()
					}
					if gone >= 1 {
						return
					}
					// Two halves part and drop within the box margin.
					fade := s.Palette.Danger.Alpha(1 - gone)
					drop := (r.Y + r.H - b.Y - b.H) * gone
					gap := (b.X - r.X) * gone
					p.Clip(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
						p.FillPath(heart(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
					})
					p.Clip(ui.Rect{X: b.X + b.W/2 + gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
						p.FillPath(heart(ui.Rect{X: b.X + gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
					})
				}))
			}
		})
	})
	return root
}

// body is the heart's rect, leaving room for a break.
func body(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + r.W*0.14, Y: r.Y + r.H*0.04, W: r.W * 0.72, H: r.H * 0.72}
}
