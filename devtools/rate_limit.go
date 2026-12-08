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
	t := ui.Untrack(c.Theme)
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
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleStatus)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("gauge", ink, t.Space(9))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
				n := kit.Numeric(fmt.Sprintf("%.0f%%", pct)).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				n.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
			})
			// 两枚标签互斥：各带一个 key，切分支时身份不串。
			if used >= limit {
				kit.Arrive(kit.Chip(o.Limited, s.Palette.Danger), s.Transform{Scale: 0.8}, 0).Key("limited")
			} else {
				kit.Chip(fmt.Sprintf(o.Left, number(limit-used)), ink).Key("left")
			}
		})
		meter(float32(min(1, share)), ink).Style(s.Height(t.Space(2)))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			kit.Muted(fmt.Sprintf(o.Used, number(used), number(limit))).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			if reset.IsZero() {
				return
			}
			// 倒计时是信号：这一行跟着每秒的读数重建，跨过零点时换回标题。
			left := countdown(reset)
			ui.Dynamic(func() {
				text := o.Reset
				if secs := left.Get(); secs > 0 {
					text = fmt.Sprintf(o.Resets, span(secs))
				}
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					glyph("timer", 14).Style(s.TextColor(s.Palette.TextMuted))
					kit.Numeric(text).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			})
		})
	})
	return root
}
