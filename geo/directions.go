package geo

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one route leg; Turn names an icon.
type Step struct {
	Text, Turn string
	Meters     float64
	Minutes    int
}

// DirectionsOptions word the route and its arrival.
type DirectionsOptions struct {
	Title, Time, Hours, Arrive string
	Imperial                   bool
	Units                      Units
}

// Directions lists a route's steps on a rail, with totals.
func Directions(steps []Step, o DirectionsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Directions")
	def(&o.Time, "%d min")
	def(&o.Hours, "%d h %d min")
	def(&o.Arrive, "You have arrived")
	o.Units.fill()
	if len(steps) == 0 {
		panic(fmt.Sprintf("geo: Directions %q needs steps", o.Title))
	}
	total, minutes := 0.0, 0
	for _, s := range steps {
		if strings.TrimSpace(s.Text) == "" || strings.TrimSpace(s.Turn) == "" || s.Minutes < 0 || s.Minutes > 100000 {
			panic(fmt.Sprintf("geo: Directions step %q needs text, a turn icon and 0 to 100,000 minutes", s.Text))
		}
		meters("Directions", s.Text, s.Meters)
		total += s.Meters
		minutes += s.Minutes
	}
	meters("Directions", o.Title, total)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			tile("route", style.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(1.5))).Children(func() {
			chip := func(mark, text string) {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999), style.Background(style.Palette.SurfaceHover)).Children(func() {
					glyph(mark, 12).Style(style.TextColor(style.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(text).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(56)), style.SingleLine(true))
				})
			}
			chip("navigation", span(total, o.Imperial, o.Units))
			chip("clock", duration(minutes, o.Time, o.Hours))
		})
		list := ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleList)
		list.Children(func() {
			row := func(i int, mark, text, meta string, ink style.Color, last bool) {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				r := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch))
				kit.Stagger(list, r, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(t.Space(8)), style.NoShrink(true), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(8), t.Space(8)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() {
							glyph(mark, 16)
						})
						if !last {
							// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MinHeight(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(style.Width(t.Space(0.5)), style.Grow(1), style.MinHeight(t.Space(2)), style.Background(style.Palette.Border))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5), 0, t.Space(3), 0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(style.FontSize(t.Rem(0.84)), style.Width(style.Fill))
						if meta != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(meta).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
						}
					})
				})
			}
			for i, s := range steps {
				meta := ""
				if s.Meters > 0 {
					meta = span(s.Meters, o.Imperial, o.Units)
				}
				ink := style.Palette.Accent
				if i > 0 {
					ink = style.Palette.TextMuted
				}
				row(i, s.Turn, s.Text, meta, ink, false)
			}
			row(len(steps), "flag", o.Arrive, "", style.Palette.Danger, true)
		})
	})
}
