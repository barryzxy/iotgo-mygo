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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Direction(s.Horizontal)).Role(ui.RoleGroup)
	root.Children(func() {
		stats := []struct {
			label string
			value int
		}{{o.Posts, posts}, {o.Followers, followers}, {o.Following, following}}
		for i, stat := range stats {
			cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(3), t.Space(2))).Key(i)
			if i > 0 {
				cell.Style(s.BorderWidth(0, 0, 0, 1)).Style(s.BorderColor(s.Palette.Border))
			}
			kit.Arrive(cell, s.Transform{Y: t.Space(1)}, time.Duration(i)*60*time.Millisecond).Children(func() {
				kit.Numeric(number(stat.value)).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.Wrap(true), s.TextAlign(s.Center))
				kit.Muted(stat.label).Style(s.FontSize(t.Rem(0.75)), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
		}
	})
	return root
}
