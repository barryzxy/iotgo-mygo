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
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("activity", o.Title, func() {
			share := float64(up) / float64(len(days))
			kit.Chip(fmt.Sprintf(o.Uptime, fmt.Sprintf("%.2f%%", 100*share)), statusInk(t, Up).Mix(t.Danger, unit(share < 0.99)))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			hover := -1
			// TODO(mygo 1.0): .Height(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bars := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(10)), s.Gap(t.Space(0.5)), s.Align(s.Stretch))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			sweep := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			bars.Children(func() {
				for i, day := range days {
					bar := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Key(i)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if bar.Hovered() {
						hover = i
					}
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					ink := ui.AnimateColorTo(func() style.Color {
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						return statusInk(t, day.Status).Alpha(0.75 + 0.25*unit(bar.Hovered()))
					}, ui.Snappy).Get()
					grow := min(1, max(0, sweep*float32(len(days)+6)-float32(i))/6)
					bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						h := r.H * grow
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, t.Space(0.5))
					}))
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				if hover < 0 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(days[0].Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(days[len(days)-1].Label).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
					return
				}
				day := days[hover]
				// TODO(mygo 1.0): .Background(statusInk(t, day.Status)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(statusInk(t, day.Status)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(day.Label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.States[day.Status]).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	return root
}
