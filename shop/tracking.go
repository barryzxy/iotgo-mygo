package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrackEvent is one carrier event; Done ones come first.
type TrackEvent struct {
	Label, Location string
	Time            time.Time
	Done            bool
}

// TrackingOptions lay out event times.
type TrackingOptions struct{ Time string }

// Tracking shows carrier events on a rail, latest done ringed.
func Tracking(events []TrackEvent, o TrackingOptions) ui.Element {
	c := ui.Current()
	if len(events) == 0 {
		panic("shop: Tracking needs events")
	}
	current := -1
	for i, e := range events {
		if e.Label == "" || e.Location == "" || e.Done && i != current+1 {
			panic(fmt.Sprintf("shop: Tracking event %q needs text, a location, and done events first", e.Label))
		}
		if e.Done {
			current = i
		}
	}
	def(&o.Time, "Jan 2, 15:04")
	t := c.Theme()
	rail := func(i int) s.Color {
		if i <= 0 || i >= len(events) {
			return s.Palette.Border.Alpha(0)
		}
		return t.Border.Mix(t.Success, unit(events[i].Done))
	}
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	root.Children(func() {
		for i, e := range events {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			on := i == current
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
			kit.Stagger(root, row, i).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(t.Space(5)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(rail(i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Space(1.5)), s.Background(rail(i)))
					dot := ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.NoShrink(true), s.Radius(999))
					switch {
					case on:
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						dot.Style(s.Background(s.Palette.Accent)).Style(s.BorderWidth(t.Space(1)*max(0, dot.AnimateTo("ring", 1, ui.Bouncy))), s.BorderColor(s.Palette.Accent.Alpha(0.25))).Style(s.Width(t.Space(4)), s.Height(t.Space(4)))
					case e.Done:
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						dot.Style(s.Background(s.Palette.Success))
					default:
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						dot.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
					}
					// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(rail(i + 1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(0.5)), s.Grow(1), s.Background(rail(i+1)))
				})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5), 0, t.Space(4), 0)).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						label := ui.Text(e.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
						if on {
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							label.Style(s.FontWeight(s.Bold))
						} else if !e.Done {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							label.Style(s.TextColor(s.Palette.TextMuted))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(e.Time.Format(o.Time)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
						ui.Icon(icon.Must("map-pin")).Style(s.Width(12), s.Height(12))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(e.Location).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
			})
		}
	})
	return root
}
