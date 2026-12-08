package devtools

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delivery is one webhook send; Status 0 means no response.
type Delivery struct {
	ID, Event, URL, When string
	Status, Attempts     int
}

// WebhooksOptions word the panel; Retry takes the event name.
type WebhooksOptions struct{ Title, Retry, Again, Attempt, Attempts, Timeout, Failing, Delivered string }

// Webhooks lists deliveries; Retry sets retry; cue Send.
func Webhooks(deliveries []Delivery, retry *string, o WebhooksOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Webhooks")
	if retry == nil || len(deliveries) == 0 {
		panic(fmt.Sprintf("devtools: Webhooks %q needs deliveries and a retry target", o.Title))
	}
	ids := make([]string, len(deliveries))
	failing := 0
	for i, d := range deliveries {
		if d.Event == "" || d.URL == "" || d.Attempts < 1 || d.Status != 0 && (d.Status < 100 || d.Status > 599) {
			panic(fmt.Sprintf("devtools: Webhooks %q needs an event, URL, one attempt and a status of 0 or 100-599", d.ID))
		}
		ids[i] = d.ID
		if failed(d) {
			failing++
		}
	}
	unique("Webhooks", ids)
	def(&o.Retry, "Retry %s")
	def(&o.Again, "Retry")
	def(&o.Attempt, "%d attempt")
	def(&o.Attempts, "%d attempts")
	def(&o.Timeout, "Timeout")
	def(&o.Failing, "%d failing")
	def(&o.Delivered, "All delivered")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("webhook", o.Title, func() {
			if failing > 0 {
				kit.Chip(fmt.Sprintf(o.Failing, failing), s.Palette.Danger)
				return
			}
			kit.Chip(o.Delivered, s.Palette.Success)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, d := range deliveries {
				bad := failed(d)
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(d.ID)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())).Mix(s.Palette.Danger.Alpha(0.05), unit(bad))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Box().Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius*0.6), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.
								Accent), s.NoShrink(true)).Children(func() {
								ui.Text(d.Event).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(32)), s.SingleLine(true))
							})
							if d.When != "" {
								kit.Muted(d.When).Style(s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
							}
						})
						kit.Muted(d.URL).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
					ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(0.75)), s.Align(s.End)).Children(func() {
						code, ink := strconv.Itoa(d.Status), s.Palette.Success
						if d.Status == 0 {
							code = o.Timeout
						}
						if bad {
							ink = s.Palette.Danger
						}
						kit.Chip(code, ink)
						format := o.Attempts
						if d.Attempts == 1 {
							format = o.Attempt
						}
						kit.Muted(fmt.Sprintf(format, d.Attempts)).Style(s.FontSize(t.Rem(0.65)), s.NoShrink(true))
					})
					if !bad {
						return
					}
					b := outline(fmt.Sprintf(o.Retry, d.Event), o.Again, "rotate-cw", s.Palette.Accent)
					b.OnClick(func() {
						*retry = d.ID
						root.SetChanged()
						sound.Play(sound.Send)
						kit.Log("Webhooks", "retry", "index", i, "attempts", d.Attempts)
					})
				})
			}
		})
	})
	return root
}

// failed says a delivery got no 2xx reply.
func failed(d Delivery) bool { return d.Status < 200 || d.Status > 299 }
