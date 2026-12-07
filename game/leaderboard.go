package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Player is one ranked player; Prev 0 means new.
type Player struct {
	Name  string
	Score int64
	Prev  int
}

// LeaderboardOptions word the board.
type LeaderboardOptions struct{ Title, New string }

// Leaderboard ranks players by score with movement arrows.
func Leaderboard(players []Player, o LeaderboardOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Leaderboard")
	if len(players) == 0 {
		panic(fmt.Sprintf("game: Leaderboard %q needs players", o.Title))
	}
	names := make([]string, len(players))
	for i, p := range players {
		if p.Prev < 0 || i > 0 && p.Score > players[i-1].Score {
			panic(fmt.Sprintf("game: Leaderboard %q needs scores high to low and a last rank of at least 0", p.Name))
		}
		names[i] = p.Name
	}
	unique("Leaderboard", names)
	def(&o.New, "New")
	t := c.Theme()
	medals := []s.Color{s.Palette.Warning, s.Palette.TextMuted, t.Warning.Mix(t.Danger, 0.45)}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("trophy", o.Title, func() { kit.Chip(fmt.Sprint(len(players)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, p := range players {
				rank := i + 1
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true}))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					badge := ui.Box().Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
					if i < 3 {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						badge.Background(medals[i].Alpha(0.18)).TextColor(medals[i])
					}
					badge.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprint(rank)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					display.Avatar(p.Name, nil).Size(t.Space(8), t.Space(8))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					move(p.Prev, rank, o.New)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(number(p.Score)).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
	})
	return root
}

// move shows how far a player climbed or fell.
func move(prev, rank int, fresh string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(t.Space(12)), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Justify(s.End)).Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(prev - rank)
		switch {
		case prev == 0:
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(fresh, s.Palette.Accent), s.Transform{Scale: 0.7}, 0)
		case prev > rank:
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph("arrow-up", 14).Style(s.TextColor(s.Palette.Success), s.NoShrink(true)), s.Transform{Y: t.Space(2)}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fmt.Sprint(prev-rank)).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.MinWidth(0), s.SingleLine(true))
		case prev < rank:
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph("arrow-down", 14).Style(s.TextColor(s.Palette.Danger), s.NoShrink(true)), s.Transform{Y: -t.Space(2)}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fmt.Sprint(rank-prev)).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.MinWidth(0), s.SingleLine(true))
		default:
			ui.Box().Size(t.Space(2.5), t.Space(0.5)).Style(s.Radius(999), s.Background(s.Palette.TextMuted))
		}
	})
}
