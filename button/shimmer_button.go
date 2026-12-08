package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShimmerButton sweeps a sheen across itself in a loop.
func ShimmerButton(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	phase := ui.Loop(1400*time.Millisecond, ui.Linear)
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		w := r.W / 3
		x := r.X - w + (r.W+2*w)*phase.Get()
		g := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: s.Palette.Accent.Alpha(0), At: 0},
			{Color: s.Palette.AccentText.Alpha(0.18), At: 0.5},
			{Color: s.Palette.Accent.Alpha(0), At: 1},
		}}
		p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, g, 0)
	}))
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
