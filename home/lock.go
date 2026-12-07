package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockOptions set the hold; Lock and Unlock take names.
type LockOptions struct {
	Hold                                               time.Duration
	Locked, Unlocked, Lock, Unlock, HoldLock, HoldOpen string
}

// Lock locks and unlocks after a held press; cue Success.
func Lock(name string, locked *bool, o LockOptions) ui.Element {
	c := ui.Current()
	if o.Hold == 0 {
		o.Hold = 600 * time.Millisecond
	}
	if strings.TrimSpace(name) == "" || locked == nil || o.Hold < 100*time.Millisecond || o.Hold > 5*time.Second {
		panic(fmt.Sprintf("home: Lock %q needs a locked state and a hold of 0.1 to 5 s", name))
	}
	def(&o.Locked, "Locked")
	def(&o.Unlocked, "Unlocked")
	def(&o.Lock, "Lock %s")
	def(&o.Unlock, "Unlock %s")
	def(&o.HoldLock, "Hold to lock")
	def(&o.HoldOpen, "Hold to unlock")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return time.Time{} })
	presses := ui.Local(root, "presses", func() int { return 0 })
	held := ui.Local(root, "held", func() bool { return false })
	done := ui.Local(root, "done", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.NoShrink(true))
		label := o.Unlock
		if !*locked {
			label = o.Lock
		}
		size := t.Space(22)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("lock")
		b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(label, name)).Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
		now := c.Now()
		// Dragged's ok holds for the whole press, inside or out.
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		_, _, down := b.Dragged()
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		pressed := b.Pressed()
		if down && !*held {
			*since, *done = now, false
			*presses++
		}
		*held = down
		if down && !pressed {
			*done = true
		}
		if pressed && !*done {
			if left := o.Hold - now.Sub(*since); left > 0 {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(left + time.Millisecond)
			} else {
				*locked, *done = !*locked, true
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Lock", "turned", "locked", *locked)
			}
		}
		ink := s.Palette.Success
		mark := "lock"
		if !*locked {
			ink, mark = s.Palette.Warning, "lock-open"
		}
		frames := []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}
		run := ui.KeyframeOptions{Run: uint64(2**presses + 1)}
		if pressed && !*done {
			frames = []ui.Keyframe{{Value: 0}, {At: o.Hold, Value: 1}}
			run = ui.KeyframeOptions{Run: uint64(2 * *presses)}
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		k := b.Keyframes("hold", frames, run)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", ink.Alpha(0.1).Mix(ink, 0.08*unit(b.Hovered())), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.TextColor(b.AnimateColor("ink", ink, ui.Snappy))
		b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := t.Space(1)
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
			p.StrokePath(ring(cx, cy, rr), w, ink.Alpha(0.25))
			if k > 0.01 {
				p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, ink)
			}
		}))
		b.Children(func() {
			c.Key(mark)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph(mark, size*0.36), s.Transform{Scale: 0.5, Rotate: -20}, 0)
		})
		state, hint := o.Locked, o.HoldOpen
		if !*locked {
			state, hint = o.Unlocked, o.HoldLock
		}
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.5))).Children(func() {
			c.Key(state)
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(state).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)), s.Transform{Y: t.Space(1)}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(hint).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
		})
	})
	return root
}
