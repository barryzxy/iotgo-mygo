package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Activity is one event; Actor shows an avatar, else Icon.
type Activity struct {
	ID, Actor, Text, Time, Icon string
}

// ActivityFeedOptions word the card.
type ActivityFeedOptions struct{ Title, Empty string }

// ActivityFeed lists recent events; new rows slide in.
func ActivityFeed(events []Activity, o ActivityFeedOptions) ui.Element {
	c := ui.Current()
	ids := make([]string, len(events))
	for i, event := range events {
		if event.Text == "" || event.Time == "" {
			panic(fmt.Sprintf("dashboard: ActivityFeed event %q needs text and a time", event.ID))
		}
		ids[i] = event.ID
	}
	unique("ActivityFeed", ids)
	def(&o.Title, "Activity")
	def(&o.Empty, "No activity yet")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("activity", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			if len(events) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(theme.InsetSection.Pad())).Transition(kit.Enter).
					Children(func() {
						ui.Icon(icon.Must("inbox")).Size(20, 20).Style(s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
					})
			}
			for i, event := range events {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(event.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(events)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(events)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					if event.Actor != "" {
						display.Avatar(event.Actor, nil)
					} else {
						glyph := event.Icon
						if glyph == "" {
							glyph = "zap"
						}
						tile(glyph, palette(t, i))
					}
					spans := []ui.Span{{Text: event.Text}}
					if event.Actor != "" {
						spans = []ui.Span{{Text: event.Actor + " ", Style: s.FontWeight(700)}, {Text: event.Text}}
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Spans(spans).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(event.Time).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
