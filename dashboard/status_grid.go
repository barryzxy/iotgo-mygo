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
	t := ui.Untrack(c.Theme)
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
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		grid.Children(func() {
			for i, service := range services {
				ink := statusInk(t, service.Status)
				cell := ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.MinWidth(0)).Key(service.Name)
				cellHot := kit.Hover(cell)

				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return ink.Alpha(0.08 + 0.06*unit(cellHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(grid, cell, i).Children(func() {
					ui.Icon(icon.Must(statusGlyph(service.Status))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(ink)).
						ContentTransition(ui.ContentTransition{})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						ui.Text(service.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						meta := o.States[service.Status]
						if service.Detail != "" {
							meta += " · " + service.Detail
						}
						kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					})
				})
			}
		})
	})
	return root
}
