package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateLimitOptions word the card; Used takes used and limit.
type RateLimitOptions struct{ Title, Used, Left, Limited, Resets, Reset string }

// RateLimit shows requests against a limit; zero reset hides it.
func RateLimit(used, limit int64, reset time.Time, o RateLimitOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Rate limit")
	if used < 0 || limit <= 0 {
		panic(fmt.Sprintf("devtools: RateLimit %q needs used of at least 0 and a positive limit", o.Title))
	}
	def(&o.Used, "%s of %s requests")
	def(&o.Left, "%s left")
	def(&o.Limited, "Limited")
	def(&o.Resets, "Resets in %s")
	def(&o.Reset, "Window reset")
	t := c.Theme()
	share := float64(used) / float64(limit)
	pct := min(100, math.Round(share*100))
	if used < limit {
		pct = min(pct, 99)
	}
	ink := s.Palette.Accent
	switch {
	case used >= limit:
		ink = s.Palette.Danger
	case share >= 0.8:
		ink = s.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleStatus)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("gauge", ink, t.Space(9))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				kit.Muted(o.Title).FontSize(t.Rem(0.75)).Bold()
				n := kit.Numeric(fmt.Sprintf("%.0f%%", pct)).FontSize(t.Rem(1.4)).Bold().Shrink(0).
					ContentTransition(ui.ContentTransition{Numeric: true})
				n.TextColor(n.AnimateColor("ink", ink, ui.Snappy))
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(used >= limit)
			if used >= limit {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Limited, s.Palette.Danger), s.Transform{Scale: 0.8}, 0)
			} else {
				kit.Chip(fmt.Sprintf(o.Left, number(limit-used)), ink)
			}
		})
		// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		meter(float32(min(1, share)), ink).Style(s.Height(t.Space(2)))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			kit.Muted(fmt.Sprintf(o.Used, number(used), number(limit))).FontSize(t.Rem(0.75)).Grow(1).MinWidth(0).Wrap()
			if reset.IsZero() {
				return
			}
			left := countdown(reset)
			text := o.Reset
			if left > 0 {
				text = fmt.Sprintf(o.Resets, span(left))
			}
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				glyph("timer", 14).Style(s.TextColor(s.Palette.TextMuted))
				kit.Numeric(text).FontSize(t.Rem(0.75)).TextColor(s.Palette.TextMuted).Shrink(0).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	return root
}
