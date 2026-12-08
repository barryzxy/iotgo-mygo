package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowerOptions tune a Follower.
type FollowerOptions struct {
	Height float32
}

var lag = ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.3}}

// Follower's dot trails the pointer on a spring.
func Follower(o FollowerOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := positive("Follower", "Height", o.Height, t.Space(40))
	stage := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	size := func() []float32 { b := stage.LayoutBounds(); return []float32{b.W, b.H} }
	used := size()
	kit.Settle(stage, used, size)
	pos := ui.NewSignal(ui.Point{})
	over := ui.NewSignal(false)
	center := func() ui.Point {
		b := stage.LayoutBounds()
		w := b.W
		if w <= 0 {
			w = c.Size().Get().Width
		}
		return ui.Point{X: w / 2, Y: h / 2}
	}
	stage.OnPointerMove(func(x, y float32) {
		pos.Set(ui.Point{X: x, Y: y})
		over.Set(true)
	})
	stage.OnHover(func(in bool) {
		if !in {
			over.Set(false)
			pos.Set(center())
		}
	})
	d := t.Space(4)
	ax := ui.AnimateTo(func() float32 {
		if !over.Get() {
			return center().X - d/2
		}
		return pos.Get().X - d/2
	}, lag)
	ay := ui.AnimateTo(func() float32 {
		if !over.Get() {
			return center().Y - d/2
		}
		return pos.Get().Y - d/2
	}, lag)
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		stage.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(ax.Get), s.Top(ay.Get), s.Radius(999), s.Background(s.Palette.Accent), s.Width(d), s.Height(d))
		})
	})
}
