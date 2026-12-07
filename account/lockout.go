package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockoutOptions word the card.
type LockoutOptions struct{ Title, Note, Wait, Ready string }

// Lockout counts down a sign-in lock from from to until.
func Lockout(from, until time.Time, o LockoutOptions) ui.Element {
	c := ui.Current()
	if !until.After(from) || until.Unix() <= from.Unix() {
		panic(fmt.Sprintf("account: Lockout %q needs until at least a second after from", o.Title))
	}
	def(&o.Title, "Too many attempts")
	def(&o.Note, "For your security, sign-in is paused.")
	def(&o.Wait, "Try again in")
	def(&o.Ready, "You can try again now")
	t := c.Theme()
	now := c.Now()
	left := max(0, until.Sub(now))
	// Whole seconds from Unix times: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	secs = max(0, secs)
	if left > 0 {
		if frac == 0 {
			frac = time.Second
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(min(left, frac+time.Millisecond))
	}
	total := until.Unix() - from.Unix()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleStatus)
	root.Children(func() {
		locked := secs > 0
		ink, mark := s.Palette.Danger, "lock"
		if !locked {
			ink, mark = s.Palette.Success, "lock-open"
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(locked)
		// TODO(mygo 1.0): .Background(ink.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		halo := ui.Box().Size(t.Space(16), t.Space(16)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.1)), s.TextColor(ink))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(halo, s.Transform{Scale: 0.6, Rotate: -12}, 0).Children(func() { glyph(mark, 28) })
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.TextAlign(s.Center))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center))
		if !locked {
			c.Key("ready")
			note("circle-check", o.Ready, s.Palette.Success)
			return
		}
		c.Key("wait")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Wait).Style(s.FontSize(t.Rem(0.78)))
			parts := fmt.Sprintf("%02d:%02d", secs/60%60, secs%60)
			if secs >= 3600 {
				parts = fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(parts).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold), s.Font("monospace"), s.NoShrink(true))
			meter(float32(float64(secs)/float64(total)), s.Palette.Danger)
		})
	})
	return root
}
