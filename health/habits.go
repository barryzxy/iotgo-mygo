package health

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HabitsOptions word the grid; Cell takes habit and day.
type HabitsOptions struct{ Title, Cell, Streak string }

// Habits toggles habits by day with streaks; cue Toggle.
func Habits(habits, days []string, done *[][]bool, o HabitsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Habits")
	if done == nil || len(habits) == 0 || len(days) == 0 || len(days) > 14 || len(*done) != len(habits) {
		panic(fmt.Sprintf("health: Habits %q needs habits, 1 to 14 days and a row of marks per habit", o.Title))
	}
	for i, row := range *done {
		if len(row) != len(days) {
			panic(fmt.Sprintf("health: Habits %q row %q has %d marks for %d days", o.Title, habits[i], len(row), len(days)))
		}
	}
	unique("Habits", habits)
	unique("Habits", days)
	def(&o.Cell, "%s on %s")
	def(&o.Streak, "%d")
	t := c.Theme()
	cell := t.Space(8)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("calendar-check", o.Title, nil)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		view.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Column().Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(3)))
			grid.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(26)), s.NoShrink(true))
					for _, d := range days {
						kit.Muted(d).FontSize(t.Rem(0.62)).Width(cell).Shrink(0).TextAlign(s.Center).SingleLine()
					}
					// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(10)), s.NoShrink(true))
				})
				for i, h := range habits {
					marks := (*done)[i]
					streak := 0
					for j := len(marks) - 1; j >= 0 && marks[j]; j-- {
						streak++
					}
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(strconv.Quote(h))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center))
					kit.Stagger(grid, row, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(h).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(t.Space(26)), s.NoShrink(true), s.SingleLine(true))
						// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						for j, on := range marks {
							c.Key(strconv.Quote(days[j]))
							// TODO(mygo 1.0): .Radius(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Cell, h, days[j])).Checked(on).Size(cell, cell).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1.5))))
							b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(t.Border, 0.5*unit(b.Hovered())).Mix(t.Success, unit(on)), ui.Snappy))
							b.TextColor(s.Palette.AccentText)
							b.Children(func() {
								if on {
									c.Key("check")
									// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
									kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.3}, 0)
								}
							})
							if b.Clicked() {
								(*done)[i][j] = !on
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("Habits", "toggled", "habit", i, "day", j, "on", !on)
							}
						}
						// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.Warning.Mix(t.TextMuted, unit(streak == 0))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(t.Space(10)), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Justify(s.End), s.TextColor(t.Warning.Mix(t.TextMuted, unit(streak == 0)))).Children(func() {
							glyph("flame", 14)
							kit.Numeric(fmt.Sprintf(o.Streak, streak)).FontSize(t.Rem(0.76)).Bold().Shrink(0).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
					})
				}
			})
		})
	})
	return root
}
