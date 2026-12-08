package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Achievement is one goal; Goal 0 means no progress bar.
type Achievement struct {
	Name, Text, Icon, When string
	Goal, Progress         int
	Unlocked               bool
}

// AchievementsOptions word the list; Count takes unlocked and total.
type AchievementsOptions struct{ Title, Count, Progress string }

// Achievements lists locked and unlocked achievements.
func Achievements(list []Achievement, o AchievementsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Achievements")
	if len(list) == 0 {
		panic(fmt.Sprintf("game: Achievements %q needs achievements", o.Title))
	}
	names := make([]string, len(list))
	got := 0
	for i, a := range list {
		if a.Icon == "" || a.Goal < 0 || a.Progress < 0 || a.Progress > a.Goal {
			panic(fmt.Sprintf("game: Achievements %q needs an icon and 0 <= progress <= goal", a.Name))
		}
		names[i] = a.Name
		if a.Unlocked {
			got++
		}
	}
	unique("Achievements", names)
	def(&o.Count, "%d of %d unlocked")
	def(&o.Progress, "%d / %d")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("medal", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, got, len(list)), s.Palette.Warning) })
		rows := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		rows.Children(func() {
			for i, a := range list {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(a.Name)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(rows, row, i).Children(func() {
					// 图标按解锁与否换键：换了身份，锁与奖章不共用同一段露面动画。
					if a.Unlocked {
						kit.Arrive(tile(a.Icon, s.Palette.Warning, t.Space(10)), s.Transform{Scale: 0.6, Rotate: -15}, 0).Key(a.Unlocked)
					} else {
						tile("lock", s.Palette.TextMuted, t.Space(10)).Key(a.Unlocked)
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						name := ui.Text(a.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if !a.Unlocked {
							name.Style(s.TextColor(s.Palette.TextMuted))
						}
						if a.Text != "" {
							kit.Muted(a.Text).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.Wrap(true))
						}
						if !a.Unlocked && a.Goal > 0 {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
								ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
									meter(float32(float64(a.Progress)/float64(a.Goal)), s.Palette.Accent).Style(s.Height(t.Space(1.25)))
								})
								kit.Muted(fmt.Sprintf(o.Progress, a.Progress, a.Goal)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.65)), s.NoShrink(true))
							})
						}
					})
					if a.Unlocked {
						ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.End)).Children(func() {
							glyph("circle-check", 16).Style(s.TextColor(s.Palette.Success))
							if a.When != "" {
								kit.Muted(a.When).Style(s.FontSize(t.Rem(0.65)), s.NoShrink(true))
							}
						})
					}
				})
			}
		})
	})
	return root
}
