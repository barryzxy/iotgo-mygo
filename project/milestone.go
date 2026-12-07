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
	t := c.Theme()
	reached := value == 1
	ink := s.Palette.Accent
	if reached {
		ink = s.Palette.Success
	}
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3)))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(root.AnimateColor("gem", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				gem := ui.Box().Size(t.Space(5.5), t.Space(5.5)).Rotate(45).Style(s.Radius(t.Space(1)), s.Background(root.AnimateColor("gem", ink, ui.Snappy)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(gem, s.Transform{Scale: 0.4, Rotate: -90}, 0)
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("flag", 12)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Date, date).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
			if reached {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("done")
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
			} else {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Percent, int(math.Floor(value*100)))).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(ink))
			}
		})
		progress(value, ink)
	})
	return root
}
