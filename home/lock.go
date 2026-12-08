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
	t := ui.Untrack(c.Theme)
	lockedSig := ptr(locked)
	// The press lives in closure state, not ui.Local: handlers move it and the
	// build pass runs once. done ends the current press, early or not.
	done := true
	var cancel func()
	// The ring fills across the hold; it plays on press and resets when
	// the press ends.
	prog := ui.NewAnimated(0.0, ui.Animation{})
	endPress := func() {
		done = true
		if cancel != nil {
			cancel()
			cancel = nil
		}
		prog.Stop()
		prog.Jump(0)
	}
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.NoShrink(true))
		size := t.Space(22)
		baseInk := func() s.Color {
			if lockedSig.Get() {
				return s.Palette.Success
			}
			return s.Palette.Warning
		}
		b := kit.Press(ui.ButtonBase().
			Label(func() string {
				if lockedSig.Get() {
					return fmt.Sprintf(o.Unlock, name)
				}
				return fmt.Sprintf(o.Lock, name)
			}).
			Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key("lock")
		// The press captures the pointer, so moves outside the button still arrive;
		// leaving is what cancels the hold, exactly as the old inside-or-out ok did.
		b.OnPointer(func(e ui.PointerEvent) {
			switch e.Kind {
			case ui.PointerPress:
				done = false
				prog.Play([]ui.Keyframe{{Value: 0}, {At: o.Hold, Value: 1}}, ui.KeyframeOptions{})
				cancel = c.After(o.Hold+time.Millisecond, func() {
					if !done {
						endPress()
						lockedSig.Set(!lockedSig.Peek())
						sound.Play(sound.Success)
						kit.Log("Lock", "turned", "locked", lockedSig.Peek())
					}
				})
			case ui.PointerMove:
				if !done && (e.X < 0 || e.X > size || e.Y < 0 || e.Y > size) {
					endPress()
				}
			case ui.PointerRelease, ui.PointerCancel:
				endPress()
			}
		})
		hover := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			ink := baseInk()
			return ink.Alpha(0.1).Mix(ink, 0.08*unit(hover.Get()))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(baseInk, ui.Snappy).Get))
		col := ui.AnimateColorTo(baseInk, ui.Snappy)
		b.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := t.Space(1)
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
			p.StrokePath(ring(cx, cy, rr), w, col.Get().Alpha(0.25))
			if k := prog.Get(); k > 0.01 {
				p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, col.Get())
			}
		}))
		b.Children(func() {
			// The glyph re-pops when the bolt flips, the way the keyed Arrive did.
			ui.Dynamic(func() {
				mark := "lock"
				if !lockedSig.Get() {
					mark = "lock-open"
				}
				kit.Arrive(glyph(mark, size*0.36), s.Transform{Scale: 0.5, Rotate: -20}, 0).Key(mark)
			})
		})
		ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.5))).Children(func() {
			ui.Dynamic(func() {
				state, hint := o.Locked, o.HoldOpen
				if !lockedSig.Get() {
					state, hint = o.Unlocked, o.HoldLock
				}
				kit.Arrive(ui.Text(state).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(baseInk()), s.NoShrink(true)), s.Transform{Y: t.Space(1)}, 0).Key(state)
				kit.Muted(hint).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
			})
		})
	})
	return root
}
