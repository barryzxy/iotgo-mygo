package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Service is one service and status; Detail is a reading.
type Service struct {
	Name, Detail string
	Status       Status
}

// StatusGridOptions word the card; States name each status.
type StatusGridOptions struct {
	Title, AllUp, Issue, Issues string
	States                      [3]string
}

// StatusGrid shows services as colored cells under an overall state.
func StatusGrid(services []Service, o StatusGridOptions) ui.Element {
	c := ui.Current()
	if len(services) == 0 {
		panic("dashboard: StatusGrid needs services")
	}
	names, issues := make([]string, len(services)), 0
	for i, service := range services {
		if service.Status > Down {
			panic(fmt.Sprintf("dashboard: StatusGrid service %q has an unknown status", service.Name))
		}
		names[i] = service.Name
		if service.Status != Up {
			issues++
		}
	}
	unique("StatusGrid", names)
	def(&o.Title, "Services")
	def(&o.AllUp, "All systems operational")
	def(&o.Issue, "%d issue")
	def(&o.Issues, "%d issues")
	for i, name := range [...]string{"Operational", "Degraded", "Outage"} {
		def(&o.States[i], name)
	}
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("server", o.Title, func() {
			switch {
			case issues == 0:
				kit.Chip(o.AllUp, s.Palette.Success)
			case issues == 1:
				kit.Chip(fmt.Sprintf(o.Issue, issues), s.Palette.Warning)
			default:
				kit.Chip(fmt.Sprintf(o.Issues, issues), s.Palette.Danger)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		grid.Children(func() {
			for i, service := range services {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(service.Name)
				ink := statusInk(t, service.Status)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.MinWidth(0))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					return ink.Alpha(0.08 + 0.06*unit(cell.Hovered()))
				}, ui.Snappy).Get))
				kit.Stagger(grid, cell, i).Children(func() {
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(icon.Must(statusGlyph(service.Status))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(ink)).
						ContentTransition(ui.ContentTransition{})
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(service.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						meta := o.States[service.Status]
						if service.Detail != "" {
							meta += " · " + service.Detail
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					})
				})
			}
		})
	})
	return root
}
