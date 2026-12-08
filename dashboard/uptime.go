package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Status is a service health state.
type Status uint8

const (
	Up Status = iota
	Degraded
	Down
)

// UptimeDay is one day's service status.
type UptimeDay struct {
	Label  string
	Status Status
}

// UptimeOptions word the card; States name each status.
type UptimeOptions struct {
	Title, Uptime string
	States        [3]string
}

// Uptime shows day bars by status; hover names a day.
func Uptime(days []UptimeDay, o UptimeOptions) ui.Element {
	c := ui.Current()
	if len(days) == 0 || len(days) > 90 {
		panic("dashboard: Uptime needs 1–90 days")
	}
	up := 0
	for _, day := range days {
		if day.Label == "" || day.Status > Down {
			panic(fmt.Sprintf("dashboard: Uptime day %q needs a label and a status", day.Label))
		}
		if day.Status != Down {
			up++
		}
	}
	def(&o.Title, "Uptime")
	def(&o.Uptime, "%s uptime")
	for i, name := range [...]string{"Operational", "Degraded", "Outage"} {
		def(&o.States[i], name)
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("activity", o.Title, func() {
			share := float64(up) / float64(len(days))
			kit.Chip(fmt.Sprintf(o.Uptime, fmt.Sprintf("%.2f%%", 100*share)), statusInk(t, Up).Mix(t.Danger, unit(share < 0.99)))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// 悬停日与读数行共享：一根信号记住下标，下面的图例用 DynamicOn 跟着重建。
			hot := ui.NewSignal(-1)
			bars := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(10)), s.Gap(t.Space(0.5)), s.Align(s.Stretch))
			sweep := kit.Ramp(900*time.Millisecond, ui.EaseOut)
			bars.Children(func() {
				for i, day := range days {
					bar := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Key(i)
					barHot := kit.Hover(bar)

					ink := ui.AnimateColorTo(func() s.Color {
						return statusInk(t, day.Status).Alpha(0.75 + 0.25*unit(barHot.Get()))
					}, ui.Snappy)
					bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						// 扫过的进度按时间基在 Draw 里推进，跑满就不再索帧。
						grow := min(1, max(0, sweep(p)*float32(len(days)+6)-float32(i))/6)
						h := r.H * grow
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink.Get(), t.Space(0.5))
					}))
					bar.OnHover(func(in bool) {
						if in {
							hot.Set(i)
						} else if hot.Get() == i {
							hot.Set(-1)
						}
					})
				}
			})
			ui.DynamicOn(hot.Get, func(idx int) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					if idx < 0 {
						kit.Muted(days[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
						kit.Muted(days[len(days)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						return
					}
					day := days[idx]
					ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(statusInk(t, day.Status)))
					ui.Text(day.Label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					kit.Muted(o.States[day.Status]).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
		})
	})
	return root
}
