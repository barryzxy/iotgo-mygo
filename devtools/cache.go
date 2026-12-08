package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CacheStats describe a cache; History holds hit rates, 0..1.
type CacheStats struct {
	Hits, Misses, Keys, Evictions, Size, Capacity int64
	History                                       []float64
}

// CacheOptions word the card.
type CacheOptions struct{ Title, HitRate, Hits, Misses, Keys, Evictions, Of, Idle string }

// Cache shows a cache's hit rate and size.
func Cache(s CacheStats, o CacheOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Cache")
	if s.Hits < 0 || s.Misses < 0 || s.Keys < 0 || s.Evictions < 0 || s.Size < 0 || s.Capacity <= 0 || s.Size > s.Capacity {
		panic(fmt.Sprintf("devtools: Cache %q needs non-negative counts and a size within a positive capacity", o.Title))
	}
	for _, v := range s.History {
		if !finite(v) || v < 0 || v > 1 {
			panic(fmt.Sprintf("devtools: Cache %q hit rate %v is outside 0..1", o.Title, v))
		}
	}
	def(&o.HitRate, "hit rate")
	def(&o.Hits, "Hits")
	def(&o.Misses, "Misses")
	def(&o.Keys, "Keys")
	def(&o.Evictions, "Evictions")
	def(&o.Of, "of")
	def(&o.Idle, "No requests")
	t := c.Theme()
	requests := float64(s.Hits) + float64(s.Misses)
	rate := 0.0
	text := o.Idle
	ink := style.Palette.TextMuted
	if requests > 0 {
		rate = float64(s.Hits) / requests
		pct := rate * 100
		// Never 100% with a miss, nor 0% with a hit.
		if s.Misses > 0 {
			pct = min(pct, 99.9)
		}
		if s.Hits > 0 {
			pct = max(pct, 0.1)
		}
		text = strconv.FormatFloat(pct, 'f', 1, 64) + "%"
		switch {
		case rate >= 0.9:
			ink = style.Palette.Success
		case rate >= 0.7:
			ink = style.Palette.Warning
		default:
			ink = style.Palette.Danger
		}
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("zap", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3), t.Space(4), t.Space(4), t.Space(4))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center)).Children(func() {
				gauge := ui.Box().Style(style.Width(t.Space(26)), style.Height(t.Space(26))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				sweep := gauge.Keyframes("sweep", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				share := ui.AnimateTo(func() float32 { return float32(rate) }, ui.Smooth).Get()
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				col := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get()
				gauge.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					w := t.Space(2)
					cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w/2
					p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
					if share*sweep > 0 {
						p.StrokePath(ring(cx, cy, rr).Trim(0, share*sweep), w, col)
					}
				}))
				gauge.Children(func() {
					ui.Column().Style(style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(text).Style(style.FontSize(t.Rem(1.05)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.HitRate).Style(style.FontSize(t.Rem(0.62)), style.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Grow(1), style.MinWidth(0), style.Gap(t.Space(2)))
				grid.Children(func() {
					for i, stat := range []struct {
						name string
						n    int64
					}{{o.Hits, s.Hits}, {o.Misses, s.Misses}, {o.Keys, s.Keys}, {o.Evictions, s.Evictions}} {
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
						kit.Stagger(grid, cell, i).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(stat.name).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(number(stat.n)).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
					}
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
					glyph("hard-drive", 14).Style(style.TextColor(style.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					typography.Bytes(s.Size).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Of).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					typography.Bytes(s.Capacity).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				})
				fill := float64(s.Size) / float64(s.Capacity)
				tone := style.Palette.Accent
				if fill >= 0.9 {
					tone = style.Palette.Warning
				}
				// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				meter(float32(fill), tone).Style(style.Height(t.Space(1.5)))
			})
			if len(s.History) > 1 {
				// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				chart := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(12)))
				draw := chart.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				// Scale from just under the lowest rate, so changes show.
				lo, _ := bounds("Cache", s.History)
				lo = max(0, lo-0.05)
				chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					area := spark(r, s.History, lo, 1)
					area.LineTo(r.X+r.W, r.Y+r.H)
					area.LineTo(r.X, r.Y+r.H)
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * draw, H: r.H}, 0, func() { p.FillPath(area.Close(), ink.Alpha(0.12)) })
					p.StrokePath(spark(r, s.History, lo, 1).Trim(0, draw), t.Space(0.5), ink)
				}))
			}
		})
	})
	return root
}
