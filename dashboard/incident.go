package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IncidentEvent is one timeline entry, oldest first.
type IncidentEvent struct {
	Stage, Text, Time string
}

// IncidentOptions word the card; Meta sits under the title.
type IncidentOptions struct {
	Timeline, Meta, Ongoing, Fixed string
	Resolved                       bool
}

// Incident shows an incident, its status and timeline.
func Incident(title string, events []IncidentEvent, o IncidentOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(events) == 0 {
		panic(fmt.Sprintf("dashboard: Incident %q needs a title and events", title))
	}
	for _, event := range events {
		if event.Text == "" || event.Time == "" {
			panic(fmt.Sprintf("dashboard: Incident %q event needs text and a time", title))
		}
	}
	def(&o.Timeline, "Timeline")
	def(&o.Ongoing, "Ongoing")
	def(&o.Fixed, "Resolved")
	t := c.Theme()
	ink, glyph, state := s.Palette.Danger, "siren", o.Ongoing
	if o.Resolved {
		ink, glyph, state = s.Palette.Success, "circle-check", o.Fixed
	}
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				tile(glyph, ink)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Bold), s.Width(s.Fill))
					if o.Meta != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					}
				})
				kit.Chip(state, ink)
			})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Timeline).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(0, 0, t.Space(2), 0))
			for i, event := range events {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				last := i == len(events)-1
				dot := s.Palette.TextMuted
				if last {
					dot = ink
				}
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					rail := ui.Box().Style(s.Width(t.Space(4)), s.NoShrink(true), s.Height(s.Fill))
					rail.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						cx, d := r.X+r.W/2, t.Space(2.5)
						if !last {
							p.Fill(ui.Rect{X: cx - 0.5, Y: r.Y + t.Space(1) + d, W: 1, H: r.H - d}, s.Palette.Border, 0)
						}
						if last {
							p.Fill(ui.Rect{X: cx - d, Y: r.Y + t.Space(1.25) - d/2, W: 2 * d, H: 2 * d}, dot.Alpha(0.18), 999)
						}
						p.Fill(ui.Rect{X: cx - d/2, Y: r.Y + t.Space(1.25), W: d, H: d}, dot, 999)
					}))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(0, 0, t.Space(3), 0)).Children(func() {
						if event.Stage != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(event.Stage).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(event.Text).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(event.Time).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
