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
	t := c.Theme()
	now := c.Now()
	// Whole seconds from Unix times: Sub saturates past 292 years.
	secs := next.Unix() - now.Unix()
	if next.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs > 0 {
		frac := time.Duration((next.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
		if frac == 0 {
			frac = time.Second
		}
		c.After(frac + time.Millisecond)
	}
	text, glyph, ink, until := o.Closed, "moon", style.Palette.TextMuted, o.Opens
	if open {
		text, glyph, ink, until = o.Open, "store", style.Palette.Success, o.Closes
	}
	root := kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			tile(glyph, ink)
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					dot := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.NoShrink(true))
					core := dot.AnimateColor("ink", ink, ui.Snappy)
					beat := float32(0)
					if open {
						beat = float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(dot.Loop("pulse", 1600*time.Millisecond, ui.Linear))))
					}
					dot.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						p.Fill(r, core.Alpha(0.25*beat), 999)
						d := r.W * 0.55
						p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, core, 999)
					}))
					ui.Text(text).Style(style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
				kit.Muted(fmt.Sprintf(o.Next, next.Format(o.DateFormat))).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.SingleLine(true))
			})
		})
		if secs > 0 {

			s := secs
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
				Children(func() {
					kit.Muted(until).Style(style.FontSize(t.Rem(0.8)), style.Grow(1))
					kit.Numeric(fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.3)), style.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				}).Key("countdown")

		}
	})
	return root
}
