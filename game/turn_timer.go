package game

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurnTimerOptions word the timer; Warn defaults to 10 seconds.
type TurnTimerOptions struct {
	Turn, Over string
	Warn       time.Duration
}

// TurnTimer drains a ring; nearing deadline plays Warning once.
func TurnTimer(player string, deadline time.Time, total time.Duration, o TurnTimerOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(player) == "" || total < time.Second || o.Warn < 0 || o.Warn > total {
		panic(fmt.Sprintf("game: TurnTimer %q needs a player, a turn of a second or more and a warning within it", player))
	}
	def(&o.Turn, "%s's turn")
	def(&o.Over, "Time's up")
	if o.Warn == 0 {
		o.Warn = min(10*time.Second, total)
	}
	t := c.Theme()
	left := countdown(deadline)
	share := float32(min(1, float64(left)/total.Seconds()))
	warn := left > 0 && left <= int64(o.Warn/time.Second)
	ink := style.Palette.Success
	switch {
	case left == 0:
		ink = style.Palette.Danger
	case warn:
		ink = style.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(fmt.Sprintf(o.Turn, player))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	warned := ui.Local(root, "warned", func() time.Time { return time.Time{} })
	// TODO(mygo 1.0): .Equal is not in 1.0: see docs/ui/migration.md
	if warn && !warned.Equal(deadline) {
		*warned = deadline
		sound.Play(sound.Warning)
		kit.Log("TurnTimer", "warned", "left", left)
	}
	root.Children(func() {
		size := t.Space(24)
		dial := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		arc := dial.AnimateTo("left", share, ui.Smooth)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		col := dial.AnimateColor("ink", ink, ui.Snappy)
		if warn {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			s := 1 + 0.06*float32(dial.Loop("pulse", time.Second, ui.EaseInOut))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			dial.Style(style.ScaleX(s), style.ScaleY(s))
		}
		dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := t.Space(2)
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
			p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
			if arc > 0 {
				p.StrokePath(ring(cx, cy, rr).Trim(0, arc), w, col)
			}
		}))
		dial.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			n := kit.Numeric(clock(left)).Style(style.Font("monospace"), style.FontSize(t.Rem(1.05)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			n.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(left == 0 || warn)) }, ui.Snappy).Get))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf(o.Turn, player).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(left == 0)
			if left == 0 {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Over, style.Palette.Danger), style.Transform{Scale: 0.7}, 0)
			} else {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(clock(int64(total/time.Second))).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.NoShrink(true))
			}
		})
	})
	return root
}
