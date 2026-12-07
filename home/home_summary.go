package home

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HomeStatus is the home at a glance.
type HomeStatus struct {
	Name           string
	Inside, Energy float64
	Lights, On     int
	Locked         bool
	Alerts         int
}

// HomeSummaryOptions word the overview.
type HomeSummaryOptions struct {
	Inside, Lights, Devices, Energy, Degrees, Usage, Locked, Unlocked, Alerts string
}

// HomeSummary is an overview of the home's state.
func HomeSummary(s HomeStatus, o HomeSummaryOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(s.Name) == "" || !(s.Inside >= -60 && s.Inside <= 60) || !(s.Energy >= 0 && s.Energy <= 1e6) ||
		s.Lights < 0 || s.On < 0 || s.Alerts < 0 {
		panic(fmt.Sprintf("home: HomeSummary %q needs -60 to 60 degrees, 0 to 1e6 kWh and counts of 0 or more", s.Name))
	}
	def(&o.Inside, "Inside")
	def(&o.Lights, "Lights on")
	def(&o.Devices, "Devices on")
	def(&o.Energy, "Energy today")
	def(&o.Degrees, "%s°")
	def(&o.Usage, "%s kWh")
	def(&o.Locked, "All doors locked")
	def(&o.Unlocked, "A door is unlocked")
	def(&o.Alerts, "%d alerts")
	t := c.Theme()
	status, mark, ink := o.Locked, "shield-check", style.Palette.Success
	switch {
	case s.Alerts > 0:
		status, mark, ink = fmt.Sprintf(o.Alerts, s.Alerts), "shield-alert", style.Palette.Danger
	case !s.Locked:
		status, mark, ink = o.Unlocked, "lock-open", style.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			tile("house", style.Palette.Accent, t.Space(11), true)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(s.Name).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(ink)).Children(func() {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(mark)
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 14), style.Transform{Scale: 0.6}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(status).Style(style.FontSize(t.Rem(0.76)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		grid.Children(func() {
			stats := [4][3]string{
				{o.Inside, fmt.Sprintf(o.Degrees, strconv.FormatFloat(math.Round(s.Inside*10)/10, 'f', 1, 64)), "thermometer"},
				{o.Lights, number(s.Lights), "lightbulb"},
				{o.Devices, number(s.On), "plug"},
				{o.Energy, fmt.Sprintf(o.Usage, strconv.FormatFloat(s.Energy, 'f', 1, 64)), "zap"},
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, st := range stats {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
				kit.Stagger(grid, cell, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
						glyph(st[2], 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(st[0]).Style(style.FontSize(t.Rem(0.68)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(st[1]).Style(style.FontSize(t.Rem(1.1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
	})
	return root
}
