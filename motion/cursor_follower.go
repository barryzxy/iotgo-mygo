package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CursorFollowerOptions tune a CursorFollower stage.
type CursorFollowerOptions struct {
	Height                   float32
	Radius                   float32
	OffsetX, OffsetY         float32
	Stiffness, Damping, Mass float64
}

// CursorFollower floats a badge over the pointer while hovered.
func CursorFollower(stage func(), badge func(), o CursorFollowerOptions) ui.Element {
	c := ui.Current()
	if badge == nil {
		panic("motion: CursorFollower needs a badge")
	}
	t := ui.Untrack(c.Theme)
	o.Height = positive("CursorFollower", "Height", o.Height, t.Space(48))
	if o.Radius <= 0 {
		o.Radius = t.Radius
	}
	if o.OffsetX == 0 && o.OffsetY == 0 {
		o.OffsetX, o.OffsetY = 12, 12
	}
	over := ui.NewSignal(false)
	pos := ui.NewSignal(ui.Point{})
	root := ui.Row().Style(s.Width(s.Fill), s.Height(o.Height), s.NoShrink(true), s.Radius(o.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	root.OnHover(over.Set)
	root.OnPointerMove(func(x, y float32) { pos.Set(ui.Point{X: x, Y: y}) })
	size := root.Size()

	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 300), Damping: orFloat(o.Damping, 26), Mass: orFloat(o.Mass, 0.45)}
	targetX := func() float32 {
		if !over.Get() {
			return size.Get().Width / 2
		}
		return pos.Get().X + o.OffsetX
	}
	targetY := func() float32 {
		if !over.Get() {
			return size.Get().Height / 2
		}
		return pos.Get().Y + o.OffsetY
	}
	var tx, ty, vis *ui.Animated
	if still() {
		tx = ui.AnimateTo(targetX, ui.Snappy)
		ty = ui.AnimateTo(targetY, ui.Snappy)
		vis = ui.AnimateTo(func() float32 { return unit(over.Get()) }, ui.Snappy)
	} else {
		tx = ui.Spring(targetX, sp)
		ty = ui.Spring(targetY, sp)
		vis = ui.Spring(func() float32 { return unit(over.Get()) }, ui.SpringOptions{Duration: 160 * time.Millisecond})
	}

	return root.Children(func() {
		if stage != nil {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(stage)
		}
		ui.Show(over.Get, func() {
			// 进场那几帧的透明度与缩放都是动画值：写成绑定才看得见中间态。
			alpha := func() float32 {
				if prefersStill() {
					return 1
				}
				return clamp32(vis.Get(), 0, 1)
			}
			ui.Box().Key("cursor-badge").Style(s.Position(s.Absolute), s.Left(tx.Get), s.Top(ty.Get), s.Opacity(alpha), s.ScaleX(func() float32 { return 0.7 + 0.3*alpha() }), s.ScaleY(func() float32 { return 0.7 + 0.3*alpha() })).PassThrough(true).Children(badge)
		})
	})
}
