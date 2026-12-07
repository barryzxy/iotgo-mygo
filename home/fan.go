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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			size := t.Space(16)
			blades := ui.Box().Size(size, size).Style(style.NoShrink(true), style.Radius(999))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			blades.Background(blades.AnimateColor("bg", t.SurfaceHover.Mix(t.Accent, 0.1*unit(*speed > 0)), ui.Snappy))
			var turn float32
			if *speed > 0 {
				// Faster speeds turn in less time.
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				turn = blades.Loop("spin", time.Duration(1400 / *speed)*time.Millisecond, ui.Linear)
			}
			ink := blades.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(*speed > 0)), ui.Snappy)
			blades.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
				for i := 0; i < 3; i++ {
					a := float64(turn)*2*math.Pi + float64(i)*2*math.Pi/3
					bx, by := cx+rr*0.42*float32(math.Sin(a)), cy-rr*0.42*float32(math.Cos(a))
					p.FillPath(ring(bx, by, rr*0.3), ink.Alpha(0.85))
				}
				p.FillPath(ring(cx, cy, rr*0.16), ink)
			}))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(*speed)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, unit(*speed > 0))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(ui.Text(o.Speeds[*speed]).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.TextColor(t.TextMuted.Mix(t.Accent, unit(*speed > 0))), style.NoShrink(true)),
						style.Transform{Y: t.Space(1)}, 0)
					if o.Room != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					}
				})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(1)), style.Radius(999), style.Background(style.Palette.SurfaceHover)).Children(func() {
			for i, s := range o.Speeds {
				on := i == *speed
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s).Checked(on).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(1)), style.Radius(999)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(t.Background, unit(on || b.Hovered())), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Text, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.TextColor(t.TextMuted.Mix(t.Text, unit(on))), style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*speed = i
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Fan", "speed", "level", i)
				}
			}
		})
	})
	return root
}
