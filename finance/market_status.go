package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MarketStatusOptions word the card; Next takes the formatted time.
type MarketStatusOptions struct{ Open, Closed, Next, DateFormat, Opens, Closes string }

// MarketStatus shows open or closed with a countdown.
func MarketStatus(open bool, next time.Time, o MarketStatusOptions) ui.Element {
	c := ui.Current()
	if next.IsZero() {
		panic("finance: MarketStatus needs a next transition")
	}
	def(&o.Open, "Market open")
	def(&o.Closed, "Market closed")
	def(&o.Next, "Next %s")
	def(&o.DateFormat, "Jan 02 15:04")
	def(&o.Opens, "Opens in")
	def(&o.Closes, "Closes in")
	t := ui.Untrack(c.Theme)
	// Whole seconds from Unix times: Sub saturates past 292 years.
	now := c.Now()
	secs := next.Unix() - now.Unix()
	if next.Nanosecond() > now.Nanosecond() {
		secs++
	}
	// 计时器自己维护的状态：Effect 的首轮在装配期就跑，写上走 OwnedWrite 报备。
	left := ui.NewSignal(max(0, secs)).OwnedWrite()
	// 倒计时每秒推进一格：ui.Effect 里续一次 c.After，走到终点就停，不留常驻帧循环。
	if left.Peek() > 0 {
		ui.Effect(func() {
			var cancel func()
			var tick func()
			tick = func() {
				n := c.Now()
				s := next.Unix() - n.Unix()
				if next.Nanosecond() > n.Nanosecond() {
					s++
				}
				left.Set(max(0, s))
				if s <= 0 {
					return
				}
				frac := time.Duration((next.Nanosecond() - n.Nanosecond() + 1e9) % 1e9)
				if frac == 0 {
					frac = time.Second
				}
				cancel = c.After(frac+time.Millisecond, tick)
			}
			tick()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
	}
	text, glyph, ink, until := o.Closed, "moon", style.Palette.TextMuted, o.Opens
	if open {
		text, glyph, ink, until = o.Open, "store", style.Palette.Success, o.Closes
	}
	var beat *ui.Animated
	if open {
		// 营业时那颗点在呼吸：Loop 是常驻相位，只在开着的时候转。
		beat = ui.Loop(1600*time.Millisecond, ui.Linear)
	}
	root := kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			tile(glyph, ink)
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					dot := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.NoShrink(true))
					dot.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						w := float32(0)
						if beat != nil {
							w = float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(beat.Get())))
						}
						p.Fill(r, ink.Alpha(0.25*w), 999)
						d := r.W * 0.55
						p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, ink, 999)
					}))
					ui.Text(text).Style(style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
				kit.Muted(fmt.Sprintf(o.Next, next.Format(o.DateFormat))).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.SingleLine(true))
			})
		})
		ui.Show(func() bool { return left.Get() > 0 }, func() {
			ui.DynamicOn(left.Get, func(s int64) {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
					Children(func() {
						kit.Muted(until).Style(style.FontSize(t.Rem(0.8)), style.Grow(1))
						kit.Numeric(fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.3)), style.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					}).Key("countdown")
			})
		})
	})
	return root
}
