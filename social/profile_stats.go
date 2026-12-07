package social

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileStatsOptions are the profile count labels.
type ProfileStatsOptions struct{ Posts, Followers, Following string }

// ProfileStats rolls post, follower, and following counts.
func ProfileStats(posts, followers, following int, o ProfileStatsOptions) ui.Element {
	c := ui.Current()
	if posts < 0 || followers < 0 || following < 0 {
		panic("social: ProfileStats counts must not be negative")
	}
	def(&o.Posts, "Posts")
	def(&o.Followers, "Followers")
	def(&o.Following, "Following")
	t := c.Theme()
	root := card().Style(s.Direction(s.Horizontal)).Role(ui.RoleGroup)
	root.Children(func() {
		stats := []struct {
			label string
			value int
		}{{o.Posts, posts}, {o.Followers, followers}, {o.Following, following}}
		for i, stat := range stats {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(3), t.Space(2)))
			if i > 0 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				cell.BorderWidth(0, 0, 0, 1).BorderColor(s.Palette.Border)
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(cell, s.Transform{Y: t.Space(1)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(number(stat.value)).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.Wrap(true), s.TextAlign(s.Center))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(stat.label).Style(s.FontSize(t.Rem(0.75)), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
		}
	})
	return root
}
