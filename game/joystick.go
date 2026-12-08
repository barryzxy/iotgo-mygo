package game

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JoystickOptions word the stick.
type JoystickOptions struct{ Label string }

// Joystick drags a thumb in a circle; release springs home.
func Joystick(x, y *float32, o JoystickOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Joystick")
	// Written as in-range tests so NaN fails them.
	if x == nil || y == nil || !(*x >= -1 && *x <= 1 && *y >= -1 && *y <= 1) {
		panic(fmt.Sprintf("game: Joystick %q needs x and y in -1..1", o.Label))
	}
	t := ui.Untrack(c.Theme)
	size, thumb := t.Space(36), t.Space(14)
	reach := (size - thumb) / 2
	root := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleGroup)
	off := ui.NewSignal([2]float32{*x * reach, *y * reach})
	held := ui.NewSignal(false)
	// 位移按窗口坐标算：拇指自己在动，用它自己的盒子量会自我抵消。
	var last ui.Point
	set := func(nx, ny float32) {
		if d := float32(math.Hypot(float64(nx), float64(ny))); d > reach {
			nx, ny = nx*reach/d, ny*reach/d
		}
		off.Set([2]float32{nx, ny})
		*x, *y = nx/reach, ny/reach
		root.SetChanged()
	}
	root.Children(func() {
		k := ui.ButtonBase().Label(o.Label).Style(s.Position(s.Absolute), s.Radius(999), s.Cursor(s.CursorGrab)).Style(s.Width(thumb), s.Height(thumb))
		kHot := kit.
			Hover(k)

		k.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				held.Set(true)
				last = ev.Window
			case ui.PointerMove:
				if !held.Peek() {
					return
				}
				dx, dy := ev.Window.X-last.X, ev.Window.Y-last.Y
				last = ev.Window
				if dx == 0 && dy == 0 {
					return
				}
				cur := off.Peek()
				set(cur[0]+dx, cur[1]+dy)
			case ui.PointerRelease, ui.PointerCancel:
				if !held.Peek() {
					return
				}
				held.Set(false)
				if cur := off.Peek(); cur[0] != 0 || cur[1] != 0 {
					set(0, 0)
					sound.Play(sound.Tick)
					kit.Log("Joystick", "released")
				}
			}
		})
		px := ui.NewAnimated(off.Peek()[0], ui.Snappy)
		py := ui.NewAnimated(off.Peek()[1], ui.Snappy)
		// 跟手要硬，回中要弹：同一对动画换曲线，不换动画本身。
		ui.Watch(off.Get, func(v [2]float32, _ [2]float32) {
			spring := ui.Bouncy
			if held.Peek() {
				spring = ui.Snappy
			}
			px.Animate(v[0], spring)
			py.Animate(v[1], spring)
		})
		lift := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Snappy)
		k.Style(s.Left(func() float32 { return reach + px.Get() })).Style(s.Top(func() float32 { return reach + py.Get() }))
		k.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.AccentHover, max(lift.Get(), unit(kHot.Get())))
		}, ui.Snappy).Get)).Style(s.Shadow(func() s.BoxShadow {
			l := lift.Get()
			return s.BoxShadow{X: 0, Y: 1 + 3*l, Blur: 3 + 6*l, Spread: 0, Color: s.Palette.Text.Alpha(0.12 + 0.08*l)}
		}))
		// 画布读两个动画值，值一动就要请一帧重画。
		ui.Effect(func() { px.Get(); py.Get(); root.Repaint() })
		root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			p.FillPath(ring(cx, cy, r.W/2), s.Palette.SurfaceHover)
			p.StrokePath(ring(cx, cy, r.W/2-t.Space(0.5)), t.Space(0.5), s.Palette.Border)
			p.StrokePath(ring(cx, cy, reach*0.5), t.Space(0.25), s.Palette.Border.Alpha(0.6))
			ax, ay := px.Peek(), py.Peek()
			if ax != 0 || ay != 0 {
				var arm ui.Path
				arm.MoveTo(cx, cy).LineTo(cx+ax, cy+ay)
				p.StrokePath(&arm, t.Space(1.5), s.Palette.Accent.Alpha(0.3))
			}
		}))
	})
	return root
}
