package social

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RankedUser is one weekly leaderboard row.
type RankedUser struct {
	User  User
	Score int
}

// RankingOptions word the card; Score formats the grouped score.
type RankingOptions struct{ Title, Score string }

// Ranking shows a weekly leaderboard.
func Ranking(users []RankedUser, o RankingOptions) ui.Element {
	c := ui.Current()
	if len(users) == 0 {
		panic("social: Ranking needs users")
	}
	ids := make([]string, len(users))
	for i, row := range users {
		validUser("Ranking", row.User)
		if row.Score < 0 || i > 0 && row.Score > users[i-1].Score {
			panic(fmt.Sprintf("social: Ranking %q needs a score of at most the row above, not negative", row.User.Name))
		}
		ids[i] = row.User.ID
	}
	unique("Ranking", ids)
	def(&o.Title, "This week")
	def(&o.Score, "%s pts")
	t := c.Theme()
	medals := []s.Color{s.Palette.Warning, s.Palette.TextMuted, t.Warning.Mix(t.Danger, 0.45)}
	top := float32(max(users[0].Score, 1))
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("trophy", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, row := range users {
				line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Key(row.User.ID)
				if i == 0 {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					line.Style(s.Background(s.Palette.Warning.Alpha(0.08)))
				}
				kit.Stagger(list, line, i).Children(func() {
					rank := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					if i < len(medals) {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						rank.Style(s.Background(medals[i].Alpha(0.18))).Style(s.TextColor(medals[i]))
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						rank.Style(s.TextColor(s.Palette.TextMuted))
					}
					rank.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					avatar(row.User, t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(row.User.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// Both halves are made once: the grow runs the sequence on mount, and
						// the share eases to the row's place in the table. A Draw follows
						// nothing, so each is watched to ask for the frames it moves through.
						grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
						share := ui.AnimateTo(func() float32 { return float32(row.Score) / top }, ui.Smooth)
						ui.Watch(grow.Get, func(_, _ float32) { bar.Repaint() })
						ui.Watch(share.Get, func(_, _ float32) { bar.Repaint() })
						ink := s.Palette.Accent
						if i == 0 {
							ink = s.Palette.Warning
						}
						bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Get() * share.Get(), H: r.H}, ink, 999)
						}))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Score, number(row.Score))).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
