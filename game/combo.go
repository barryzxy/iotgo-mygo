package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboOptions word the counter; Times takes the count.
type ComboOptions struct{ Label, Times, Best, Lost string }

// Combo shows a bouncing count; losing it shows a note.
func Combo(count int, o ComboOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic(fmt.Sprintf("game: Combo %q count %d is negative", o.Label, count))
	}
	def(&o.Label, "Combo")
	def(&o.Times, "×%d")
	def(&o.Best, "Best %d")
	def(&o.Lost, "Combo lost")
	t := c.Theme()
	ink := style.Palette.Accent
	switch {
	case count >= 10:
		ink = style.Palette.Danger
	case count >= 5:
		ink = style.Palette.Warning
	}
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(o.Label)
	last := ui.NewSignal[int](count)
	best := ui.NewSignal(count)
	bump := ui.NewSignal(time.Time{})
	lost := ui.NewSignal(time.Time{})
	now := c.Now()
	if count > last.Peek() {
		*bump = now
	}
	if count == 0 && last.Peek() > 0 {
		*lost = now
	}
	last.Set(count)
	*best = max(*best, count)
	fresh := now.Sub(*bump) < 120*time.Millisecond
	gone := !lost.IsZero() && count == 0 && now.Sub(*lost) < 1500*time.Millisecond
	if fresh {
		c.After(120*time.Millisecond - now.Sub(*bump))
	}
	if gone {
		c.After(1500*time.Millisecond - now.Sub(*lost))
	}
	root.Children(func() {
		mark := "zap"
		if count >= 10 {
			mark = "flame"
		}
		kit.Arrive(tile(mark, ink, t.Space(12)), style.Transform{Scale: 0.6, Rotate: -20}, 0).Key(mark)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
			kit.Muted(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold))
			n := kit.Numeric(fmt.Sprintf(o.Times, count)).Style(style.FontSize(t.Rem(2)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			s := n.AnimateTo("bump", 1+0.3*unit(fresh), ui.Bouncy)
			n.Style(style.ScaleX(s), style.ScaleY(s)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get))
		})
		ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
			kit.Chip(fmt.Sprintf(o.Best, *best), style.Palette.Warning)
			note := kit.Chip(o.Lost, style.Palette.Danger).Key("lost")
			// A brief push off center, then the spring shakes back.
			push := float32(0)
			if gone && now.Sub(*lost) < 80*time.Millisecond {
				push = t.Space(2)
				c.After(81*time.Millisecond - now.Sub(*lost))
			}
			shake := note.AnimateTo("shake", push, ui.Bouncy)
			note.Style(style.Translate(shake, 0)).Style(ui.LiveOpacity(note.AnimateTo("shown", unit(gone), ui.Smooth)))
		})
	})
	return root
}
