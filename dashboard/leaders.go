package dashboard

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Leader is one performer; Detail is a team or role.
type Leader struct {
	Name, Detail string
	Score        int
}

// LeadersOptions word the card.
type LeadersOptions struct{ Title string }

// Leaders ranks performers by score; the top three wear medals.
func Leaders(people []Leader, o LeadersOptions) ui.Element {
	c := ui.Current()
	if len(people) == 0 {
		panic("dashboard: Leaders needs people")
	}
	names := make([]string, len(people))
	for i, person := range people {
		if person.Score < 0 || i > 0 && person.Score > people[i-1].Score {
			panic(fmt.Sprintf("dashboard: Leaders %q needs a score of zero or more, sorted high to low", person.Name))
		}
		names[i] = person.Name
	}
	unique("Leaders", names)
	def(&o.Title, "Leaderboard")
	peak := max(1, people[0].Score)
	t := ui.Untrack(c.Theme)
	medals := [...]s.Color{s.Palette.Warning, s.Palette.TextMuted, t.Warning.Mix(t.Danger, 0.45)}
	root := card()
	root.Children(func() {
		kit.CardHead("trophy", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(theme.InsetRow.Pad()))
		list.Children(func() {
			for i, person := range people {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad()), s.Radius(t.Radius)).Key(person.Name)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					rank := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					ink := s.Palette.TextMuted
					if i < len(medals) {
						ink = medals[i]
						rank.Style(s.Background(ink.Alpha(0.18)))
					}
					rank.Children(func() {
						kit.Numeric(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
					})
					display.Avatar(person.Name, nil)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(person.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							kit.Numeric(number(person.Score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
						if person.Detail != "" {
							kit.Muted(person.Detail).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
						progress(float64(person.Score)/float64(peak), s.Palette.Accent)
					})
				})
			}
		})
	})
	return root
}
