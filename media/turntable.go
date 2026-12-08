package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurntableOptions tune a Turntable.
type TurntableOptions struct {
	// Size is the record's width; zero gives the default.
	Size float32
}

// Turntable spins a record while playing; the arm swings on.
func Turntable(label string, art *ui.Bitmap, playing *bool, o TurntableOptions) ui.Element {
	c := ui.Current()
	if label == "" || playing == nil {
		panic(fmt.Sprintf("media: Turntable %q needs a label and state", label))
	}
	t := ui.Untrack(c.Theme)
	size("Turntable", label, &o.Size, t.Space(48))
	d, pad := o.Size, t.Space(4)
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	root := ui.Box().Style(s.Width(d+2*pad+t.Space(12)), s.Height(d+2*pad), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		// 播放与否是宿主字段：spin 拿它的指针起表，手臂读同一面信号，
		// 于是两者看到的是同一个 on。
		on := host(playing)
		disc := ui.Box().Style(s.Position(s.Absolute), s.Left(pad), s.Top(pad), s.Radius(999), s.Background(kit.Shade(0.88)), s.Align(s.Center), s.Justify(s.Center), s.Width(d), s.Height(d))
		turn := spin(disc, playing, 0.55)
		disc.Style(s.Rotate(func() float32 { return 360 * turn.Get() })).Draw(kit.Inside(d/2, func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for k := range 6 {
				var ring ui.Path
				ring.Circle(cx, cy, r.W*(0.24+0.04*float32(k)))
				p.StrokePath(&ring, 1, ink.Alpha(0.1))
			}
			dot := t.Space(1.5)
			p.Fill(ui.Rect{X: cx - dot/2, Y: r.Y + r.H*0.06, W: dot, H: dot}, ink.Alpha(0.35), dot/2)
		})).Children(func() {
			cover(art, d*0.36).Style(s.Radius(999))
		})
		ui.Box().Style(s.Position(s.Absolute), s.Right(pad-t.Space(1.75)), s.Top(pad-t.Space(1.75)), s.Radius(999), s.Background(s.Palette.Border), s.Width(t.Space(5.5)), s.Height(t.Space(5.5)))
		// 手臂绕顶端转：转动量读 on 的补间，按下放针、抬起回位都由它一处管。
		arm := ui.Box().Style(s.Position(s.Absolute), s.Right(pad+t.Space(1)), s.Top(pad), s.Width(t.Space(1.5)), s.Height(d*0.72), s.Radius(999), s.Background(s.Palette.TextMuted), s.Origin(0.5, 0))
		arm.Style(s.Rotate(func() float32 { return 26 * unit(on.Get()) }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Bouncy})).
			Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Left(-t.Space(1)), s.Radius(t.Space(0.75)), s.Background(s.Palette.Text), s.Width(t.Space(3.5)), s.Height(t.Space(5)))
			})
	})
}
