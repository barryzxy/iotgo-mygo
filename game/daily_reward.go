package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reward is one day's prize.
type Reward struct{ Icon, Amount string }

// DailyRewardOptions word the calendar; Day takes a number.
type DailyRewardOptions struct{ Title, Day, Claim, Done, Streak string }

// DailyReward shows days of rewards; claiming today's plays Success.
func DailyReward(rewards []Reward, claimed *int, o DailyRewardOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Daily rewards")
	if claimed == nil || len(rewards) == 0 || *claimed < 0 || *claimed > len(rewards) {
		panic(fmt.Sprintf("game: DailyReward %q needs rewards and 0 <= claimed <= days", o.Title))
	}
	for i, r := range rewards {
		if r.Icon == "" || r.Amount == "" {
			panic(fmt.Sprintf("game: DailyReward %q day %d needs an icon and amount", o.Title, i+1))
		}
	}
	def(&o.Day, "Day %d")
	def(&o.Claim, "Claim")
	def(&o.Done, "All claimed")
	def(&o.Streak, "%d-day streak")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("gift", o.Title, func() {
			if *claimed > 0 {
				kit.Chip(fmt.Sprintf(o.Streak, *claimed), s.Palette.Warning)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Box().Style(s.Columns(s.Repeat(min(7, len(rewards)), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5)))
			grid.Children(func() {
				for i, r := range rewards {
					got, today := i < *claimed, i == *claimed
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					cell.Background(cell.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6).Mix(s.Palette.Warning.Alpha(0.14), unit(today)).
						Mix(s.Palette.Success.Alpha(0.1), unit(got)), ui.Snappy))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					cell.Border(1, cell.AnimateColor("line", s.Palette.Border.Alpha(0).Mix(t.Warning, unit(today)), ui.Snappy))
					kit.Stagger(grid, cell, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Day, i+1)).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
						ui.Box().Size(22, 22).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							c.Key(got)
							if got {
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("circle-check", 22).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0)
							} else {
								// TODO(mygo 1.0): .TextColor(t.Warning.Mix(t.TextMuted, unit(!today))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								glyph(r.Icon, 22).Style(s.TextColor(t.Warning.Mix(t.TextMuted, unit(!today))))
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Amount).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
				}
			})
			all := *claimed == len(rewards)
			label := o.Claim
			if all {
				label = o.Done
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Disabled(all))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", t.Warning.Mix(t.Warning.Mix(t.Text, 0.15), unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.Background)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("gift", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !all {
				*claimed++
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("DailyReward", "claimed", "day", *claimed)
			}
		})
	})
	return root
}
