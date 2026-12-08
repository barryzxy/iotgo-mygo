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
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleGroup)
	day := ui.NewSignal(*claimed)
	root.Children(func() {
		ui.DynamicOn(day.Get, func(have int) {
			kit.CardHead("gift", o.Title, func() {
				if have > 0 {
					kit.Chip(fmt.Sprintf(o.Streak, have), s.Palette.Warning)
				}
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
				grid := ui.Box().Style(s.Columns(s.Repeat(min(7, len(rewards)), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1.5)))
				grid.Children(func() {
					for i, r := range rewards {
						got, today := i < have, i == have
						cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius)).Key(i)
						cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.SurfaceHover.Alpha(0.6).Mix(t.Warning.Alpha(0.14), unit(today)).
								Mix(t.Success.Alpha(0.1), unit(got))
						}, ui.Snappy).Get))
						cell.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0).Mix(t.Warning, unit(today)) }, ui.Snappy).Get))
						kit.Stagger(grid, cell, i).Children(func() {
							kit.Muted(fmt.Sprintf(o.Day, i+1)).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
							ui.Box().Style(s.Width(22), s.Height(22)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								if got {
									kit.Arrive(glyph("circle-check", 22).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0).Key(got)
								} else {
									glyph(r.Icon, 22).Style(s.TextColor(t.Warning.Mix(t.TextMuted, unit(!today)))).Key(got)
								}
							})
							ui.Text(r.Amount).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
						})
					}
				})
				all := have == len(rewards)
				label := o.Claim
				if all {
					label = o.Done
				}
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Disabled(all))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Warning.Mix(t.Warning.Mix(t.Text, 0.15), unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Background))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph("gift", 16)
						ui.Text(label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					if !all {
						*claimed++
						day.Set(*claimed)
						sound.Play(sound.Success)
						kit.Log("DailyReward", "claimed", "day", *claimed)
					}
				})
			})
		})
	})
	return root
}
