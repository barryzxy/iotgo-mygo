package project

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MilestoneOptions word the milestone; Percent takes a whole percent.
type MilestoneOptions struct{ Date, Percent, Done string }

// Milestone shows a diamond with date and progress.
func Milestone(title, date string, value float64, o MilestoneOptions) ui.Element {
	c := ui.Current()
	if title == "" || date == "" || value < 0 || value > 1 || !finite(value) {
		panic(fmt.Sprintf("project: Milestone %q has invalid data", title))
	}
	def(&o.Date, "Due %s")
	def(&o.Percent, "%d%%")
	def(&o.Done, "Reached")
	t := ui.Untrack(c.Theme)
	reached := value == 1
	ink := s.Palette.Accent
	if reached {
		ink = s.Palette.Success
	}
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3)))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				gem := ui.Box().Style(s.Width(t.Space(5.5)), s.Height(t.Space(5.5))).Style(s.Rotate(45)).Style(s.Radius(t.Space(1)), s.Background(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
				kit.Arrive(gem, s.Transform{Scale: 0.4, Rotate: -90}, 0)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("flag", 12)
					ui.Textf(o.Date, date).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
			if reached {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.8}, 0).Key("done")
			} else {
				kit.Numeric(fmt.Sprintf(o.Percent, int(math.Floor(value*100)))).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(ink))
			}
		})
		progress(value, ink)
	})
	return root
}
