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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("webhook", o.Title, func() {
			if failing > 0 {
				kit.Chip(fmt.Sprintf(o.Failing, failing), s.Palette.Danger)
				return
			}
			kit.Chip(o.Delivered, s.Palette.Success)
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, d := range deliveries {
				bad := failed(d)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(d.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())).Mix(s.Palette.Danger.Alpha(0.05), unit(bad)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius*0.6), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.
								Accent), s.NoShrink(true)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(d.Event).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(32)), s.SingleLine(true))
							})
							if d.When != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(d.When).Style(s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(d.URL).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
						// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(format, d.Attempts)).Style(s.FontSize(t.Rem(0.65)), s.NoShrink(true))
					})
					if !bad {
						return
					}
					b := outline(fmt.Sprintf(o.Retry, d.Event), o.Again, "rotate-cw", s.Palette.Accent)
					// TODO(mygo 1.0): this handler changes *retry, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
