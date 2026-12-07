package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is one timezone and hour offset from UTC.
type Zone struct {
	Name   string
	Offset int
}

// ZoneCompareOptions word the day shifts.
type ZoneCompareOptions struct{ Next, Prev string }

// ZoneCompare shows one UTC hour across zones, with work hours.
func ZoneCompare(hour int, zones []Zone, o ZoneCompareOptions) ui.Element {
	c := ui.Current()
	if hour < 0 || hour > 23 || len(zones) == 0 {
		panic("schedule: ZoneCompare has invalid data")
	}
	def(&o.Next, "+1 day")
	def(&o.Prev, "−1 day")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, zone := range zones {
			if zone.Name == "" || zone.Offset < -23 || zone.Offset > 23 {
				panic(fmt.Sprintf("schedule: ZoneCompare has an invalid zone %q", zone.Name))
			}
			raw := hour + zone.Offset
			local := (raw + 24) % 24
			work := local >= 9 && local < 17
			name, ink := "moon", s.Palette.TextMuted
			if local >= 6 && local < 18 {
				name, ink = "sun", s.Palette.Warning
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3)))
			kit.Stagger(root, row, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					tile(name, ink)
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(zone.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf("UTC%+d", zone.Offset)).Style(s.FontSize(t.Rem(0.7)))
					})
					if raw >= 24 || raw < 0 {
						text := o.Next
						if raw < 0 {
							text = o.Prev
						}
						kit.Chip(text, s.Palette.TextMuted)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Success, unit(work))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(time.Date(2000, 1, 1, local, 0, 0, 0, time.UTC).Format("15:04")).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Success, unit(work))))
				})
				// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				strip := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Overflow(s.Clip))
				strip.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					step := r.W / 24
					for h := range 24 {
						fill := s.Palette.SurfaceHover
						if h >= 9 && h < 17 {
							fill = s.Palette.Success.Alpha(0.3)
						}
						if h == local {
							fill = s.Palette.Accent
						}
						p.Fill(ui.Rect{X: r.X + float32(h)*step + 0.5, Y: r.Y, W: step - 1, H: r.H}, fill, 0)
					}
				}))
			})
		}
	})
	return root
}
