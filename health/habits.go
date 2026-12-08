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
	t := ui.Untrack(c.Theme)
	cell := t.Space(8)
	// 每格一条信号：底色、对勾、连击数都要跟着点一下变，视图却只装配一轮，读一次
	// (*done)[i][j] 就定格在那里。宿主指针仍是数据的出处，每次变更由 Watch 抄回去。
	cells := make([][]*ui.Signal[bool], len(habits))
	for i, marks := range *done {
		cells[i] = make([]*ui.Signal[bool], len(marks))
		for j, on := range marks {
			cells[i][j] = ui.NewSignal(on)
			ui.Watch(cells[i][j].Get, func(v, _ bool) { (*done)[i][j] = v })
		}
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("calendar-check", o.Title, nil)
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		view.Children(func() {
			grid := ui.Column().Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(3)))
			grid.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(26)), s.NoShrink(true))
					for _, d := range days {
						kit.Muted(d).Style(s.FontSize(t.Rem(0.62)), s.Width(cell), s.NoShrink(true), s.TextAlign(s.Center), s.SingleLine(true))
					}
					ui.Box().Style(s.Width(t.Space(10)), s.NoShrink(true))
				})
				for i, h := range habits {
					on := cells[i]
					row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Key(strconv.Quote(h))
					kit.Stagger(grid, row, i).Children(func() {
						ui.Text(h).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(t.Space(26)), s.NoShrink(true), s.SingleLine(true))
						for j, sig := range on {
							b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Cell, h, days[j])).Checked(sig).Style(s.Width(cell), s.Height(cell)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1.5)))).Key(strconv.Quote(days[j]))
							hot := wireHover(b)
							// 悬停与勾选都混进底色，只能各绑一个信号再交给补间：
							// s.Hover 收常量属性，装不了「跟着别的状态变」的颜色。
							b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
								return t.SurfaceHover.Mix(t.Border, 0.5*unit(hot.Get())).Mix(t.Success, unit(sig.Get()))
							}, ui.Snappy).Get), s.TextColor(s.Palette.AccentText))
							b.Children(func() {
								ui.Show(sig, func() { kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.3}, 0).Key("check") })
							})
							b.OnClick(func() {
								sig.Set(!sig.Get())
								root.SetChanged()
								sound.Play(sound.Toggle)
								kit.Log("Habits", "toggled", "habit", i, "day", j, "on", sig.Get())
							})
						}
						// 连击数读的是这一行所有格子，绑在样式与文本上，点哪格都跟着走。
						ui.Row().Style(s.Width(t.Space(10)), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Justify(s.End),
							s.TextColor(func() s.Color { return t.Warning.Mix(t.TextMuted, unit(streak(on) == 0)) })).Children(func() {
							glyph("flame", 14)
							kit.Numeric(func() string { return fmt.Sprintf(o.Streak, streak(on)) }).
								Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
					})
				}
			})
		})
	})
	return root
}

// streak counts the row's trailing marks, newest day first.
//
// 只在绑定里调用，读的是每条格子信号，所以点一下就连击数重算；从行尾往前数，
// 断一处就停，正是「最近连续做了几天」。
func streak(on []*ui.Signal[bool]) int {
	n := 0
	for j := len(on) - 1; j >= 0; j-- {
		if !on[j].Get() {
			break
		}
		n++
	}
	return n
}
