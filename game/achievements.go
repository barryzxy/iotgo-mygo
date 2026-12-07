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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("medal", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, got, len(list)), s.Palette.Warning) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		rows := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		rows.Children(func() {
			for i, a := range list {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(a.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(rows, row, i).Children(func() {
					c.Key(a.Unlocked)
					if a.Unlocked {
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(tile(a.Icon, s.Palette.Warning, t.Space(10)), s.Transform{Scale: 0.6, Rotate: -15}, 0)
					} else {
						tile("lock", s.Palette.TextMuted, t.Space(10))
					}
					// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						name := ui.Text(a.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if !a.Unlocked {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							name.TextColor(s.Palette.TextMuted)
						}
						if a.Text != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(a.Text).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.Wrap(true))
						}
						if !a.Unlocked && a.Goal > 0 {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
								ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
									// TODO(mygo 1.0): .Height(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									meter(float32(float64(a.Progress)/float64(a.Goal)), s.Palette.Accent).Style(s.Height(t.Space(1.25)))
								})
								// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf(o.Progress, a.Progress, a.Goal)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.65)), s.NoShrink(true))
							})
						}
					})
					if a.Unlocked {
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.End)).Children(func() {
							glyph("circle-check", 16).Style(s.TextColor(s.Palette.Success))
							if a.When != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
