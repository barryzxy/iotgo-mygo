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
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(fmt.Sprintf(o.Turn, player))
	warned := ui.NewSignal(time.Time{})
	if warn && !warned.Equal(deadline) {
		*warned = deadline
		sound.Play(sound.Warning)
		kit.Log("TurnTimer", "warned", "left", left)
	}
	root.Children(func() {
		size := t.Space(24)
		dial := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
		arc := dial.AnimateTo("left", share, ui.Smooth)
		col := dial.AnimateColor("ink", ink, ui.Snappy)
		if warn {
			s := 1 + 0.06*float32(dial.Loop("pulse", time.Second, ui.EaseInOut))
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
			n := kit.Numeric(clock(left)).Style(style.Font("monospace"), style.FontSize(t.Rem(1.05)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			n.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(left == 0 || warn)) }, ui.Snappy).Get))
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
			ui.Textf(o.Turn, player).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			c.Key(left == 0)
			if left == 0 {
				kit.Arrive(kit.Chip(o.Over, style.Palette.Danger), style.Transform{Scale: 0.7}, 0)
			} else {
				kit.Muted(clock(int64(total/time.Second))).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.NoShrink(true))
			}
		})
	})
	return root
}
