package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AgentAvatar is an avatar whose ring pulses while working.
func AgentAvatar(name string, image *ui.Bitmap, working func() bool) ui.Element {
	c := ui.Current()
	if name == "" {
		panic(fmt.Sprintf("agent: AgentAvatar %q needs a name", name))
	}
	t := ui.Untrack(c.Theme)
	w := t.Space(0.75)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1.25))).Label(name).Role(ui.RoleImage)
	on := ui.AnimateTo(func() float32 { return unit(working()) }, ui.Smooth)
	turnLoop := ui.Loop(1600*time.Millisecond, ui.Linear)
	pulseLoop := ui.Loop(1400*time.Millisecond, ui.Linear)
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w/2
		glow := float32(0)
		turn := float32(0)
		if on.Get() > 0 {
			glow = float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(pulseLoop.Get())))
			turn = 360 * turnLoop.Get()
		}
		amt := on.Get()
		var ring, arc ui.Path
		// Palette tokens mix as black: resolve the accent before the ring mixes it.
		p.StrokePath(ring.Circle(cx, cy, rad), w, t.Border.Mix(t.Resolve(s.Palette.Accent).Alpha(0.3+0.4*glow), amt))
		if amt > 0 {
			p.Transform(ui.Rotation(turn).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, 0.3*amt), w, s.Palette.Accent) })
		}
		p.RepaintNext()
	}))
	return root.Children(func() {
		display.Avatar(name, image)
		badge := ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(2), s.BorderColor(s.Palette.Background), s.Width(t.Space(4.5)), s.Height(t.Space(4.5)))
		badge.Style(s.ScaleX(func() float32 { return on.Get() }), s.ScaleY(func() float32 { return on.Get() }), s.Opacity(func() float32 { return on.Get() })).Children(func() {
			ui.Icon(icon.Must("sparkles")).Style(s.Width(10), s.Height(10))
		})
	})
}
