package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FanOptions word the fan; Speeds run from off to high.
type FanOptions struct {
	Room   string
	Speeds [4]string
}

// Fan sets speed; its blades spin to match; cue Tick.
func Fan(name string, speed *int, o FanOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || speed == nil || *speed < 0 || *speed > 3 {
		panic(fmt.Sprintf("home: Fan %q needs a speed of 0 to 3", name))
	}
	for i, s := range [...]string{"Off", "Low", "Medium", "High"} {
		def(&o.Speeds[i], s)
	}
	t := ui.Untrack(c.Theme)
	speedSig := ptr(speed)
	// The blades loop while a speed is set; faster speeds turn in less time.
	turn := ui.NewAnimated(0, ui.Animation{})
	spin := func(sp int) {
		if sp > 0 {
			period := time.Duration(1400/sp) * time.Millisecond
			turn.Play([]ui.Keyframe{{At: 0, Value: 0}, {At: period, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else {
			turn.Stop()
			turn.Jump(0)
		}
	}
	spin(*speed)
	ui.Watch(speedSig.Get, func(sp, _ int) { spin(sp) })
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			size := t.Space(16)
			blades := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Radius(999))
			blades.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.SurfaceHover.Mix(t.Accent, 0.1*unit(speedSig.Get() > 0))
			}, ui.Snappy).Get))
			blades.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				turnv := turn.Get()
				ink := t.TextMuted.Mix(t.Accent, unit(speedSig.Peek() > 0))
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
				for i := 0; i < 3; i++ {
					a := float64(turnv)*2*math.Pi + float64(i)*2*math.Pi/3
					bx, by := cx+rr*0.42*float32(math.Sin(a)), cy-rr*0.42*float32(math.Cos(a))
					p.FillPath(ring(bx, by, rr*0.3), ink.Alpha(0.85))
				}
				p.FillPath(ring(cx, cy, rr*0.16), ink)
			}))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					kit.Arrive(ui.Text(func() string { return o.Speeds[speedSig.Get()] }).
						Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold),
							style.TextColor(ui.AnimateColorTo(func() style.Color {
								return t.TextMuted.Mix(t.Accent, unit(speedSig.Get() > 0))
							}, ui.Snappy).Get), style.NoShrink(true)).
						ContentTransition(ui.ContentTransition{}),
						style.Transform{Y: t.Space(1)}, 0)
					if o.Room != "" {
						kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					}
				})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(1)), style.Radius(999), style.Background(style.Palette.SurfaceHover)).Children(func() {
			for i, s := range o.Speeds {
				b := kit.Press(ui.ButtonBase().Label(s).Checked(func() bool { return speedSig.Get() == i }).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(1)), style.Radius(999)))
				hover := wireHover(b)
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.SurfaceHover.Mix(t.Background, unit(speedSig.Get() == i || hover.Get()))
				}, ui.Snappy).Get))
				b.Children(func() {
					ui.Text(s).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold),
						style.TextColor(ui.AnimateColorTo(func() style.Color {
							return t.TextMuted.Mix(t.Text, unit(speedSig.Get() == i))
						}, ui.Snappy).Get), style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
				})
				b.OnClick(func() {
					if speedSig.Get() != i {
						speedSig.Set(i)
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("Fan", "speed", "level", i)
					}
				})
			}
		})
	})
	return root
}
