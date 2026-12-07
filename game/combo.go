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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(o.Label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() int { return count })
	best := ui.Local(root, "best", func() int { return count })
	bump := ui.Local(root, "bump", func() time.Time { return time.Time{} })
	lost := ui.Local(root, "lost", func() time.Time { return time.Time{} })
	now := c.Now()
	if count > *last {
		*bump = now
	}
	if count == 0 && *last > 0 {
		*lost = now
	}
	*last = count
	*best = max(*best, count)
	fresh := now.Sub(*bump) < 120*time.Millisecond
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	gone := !lost.IsZero() && count == 0 && now.Sub(*lost) < 1500*time.Millisecond
	if fresh {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(120*time.Millisecond - now.Sub(*bump))
	}
	if gone {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(1500*time.Millisecond - now.Sub(*lost))
	}
	root.Children(func() {
		mark := "zap"
		if count >= 10 {
			mark = "flame"
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(mark)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(tile(mark, ink, t.Space(12)), style.Transform{Scale: 0.6, Rotate: -20}, 0)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold))
			// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			n := kit.Numeric(fmt.Sprintf(o.Times, count)).Style(style.FontSize(t.Rem(2)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			s := n.AnimateTo("bump", 1+0.3*unit(fresh), ui.Bouncy)
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			n.Scale(s, s).TextColor(n.AnimateColor("ink", ink, ui.Snappy))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
			kit.Chip(fmt.Sprintf(o.Best, *best), style.Palette.Warning)
			c.Key("lost")
			note := kit.Chip(o.Lost, style.Palette.Danger)
			// A brief push off center, then the spring shakes back.
			push := float32(0)
			if gone && now.Sub(*lost) < 80*time.Millisecond {
				push = t.Space(2)
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(81*time.Millisecond - now.Sub(*lost))
			}
			shake := note.AnimateTo("shake", push, ui.Bouncy)
			note.Translate(shake, 0).Style(ui.LiveOpacity(note.AnimateTo("shown", unit(gone), ui.Smooth)))
		})
	})
	return root
}
