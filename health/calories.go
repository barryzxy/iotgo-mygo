package health

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CaloriesOptions word the card's ring and stats.
type CaloriesOptions struct{ Title, Left, Over, Eaten, Burned, Goal, Unit string }

// Calories rings what is left after eaten and burned.
//
// eaten 收 kit.IntValue：记一顿饭就该动一次环。burned 与 goal 是这一屏的常量（前者
// 由运动记录带入，后者是用户设的），仍收 int。
func Calories[V kit.IntValue](eaten V, burned, goal int, o CaloriesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Calories")
	read := kit.ReadInt(eaten)
	if read() < 0 || burned < 0 || goal < 1 || read() > 1e6 || burned > 1e6 || goal > 1e6 {
		panic(fmt.Sprintf("health: Calories %q needs eaten and burned of 0 to 1,000,000 and a goal of 1 or more", o.Title))
	}
	def(&o.Left, "%s left")
	def(&o.Over, "%s over")
	def(&o.Eaten, "Eaten")
	def(&o.Burned, "Burned")
	def(&o.Goal, "Goal")
	def(&o.Unit, "kcal")
	t := c.Theme()
	num := numbers()
	// 净摄入与剩余额是同一个派生链：环、字样、颜色都从 read() 走，记一口就整块跟着动。
	net := func() int { return read() - burned }
	left := func() int { return goal - net() }
	ink, word := ui.NewMemo(func() style.Color {
		if left() < 0 {
			return style.Palette.Danger
		}
		return style.Palette.Success
	}), ui.NewMemo(func() string {
		n := left()
		if n < 0 {
			return fmt.Sprintf(o.Over, num(-n))
		}
		return fmt.Sprintf(o.Left, num(n))
	})
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		dial(t.Space(30), func() float64 { return max(0, min(1, float64(net())/float64(goal))) }, ink, func() {
			ui.Column().Style(style.Gap(0), style.Align(style.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(word).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.MaxWidth(t.Space(24)), style.SingleLine(true), style.TextColor(ink)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Unit).Style(style.FontSize(t.Rem(0.66)), style.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		stats := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(2.5)))
		stats.Children(func() {
			// 三行里只有「吃了」会随记录变，但数字都交给绑定现读，形状统一，读的人不必
			// 再猜哪一行是死的。
			for i, s := range []struct {
				name, mark string
				n          func() int
				ink        style.Color
			}{{o.Goal, "target", func() int { return goal }, style.Palette.TextMuted}, {o.Eaten, "utensils", read, style.Palette.Warning}, {o.Burned, "flame", func() int { return burned }, style.Palette.Danger}} {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
				kit.Stagger(stats, row, i).Children(func() {
					// TODO(mygo 1.0): .TextColor(s.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph(s.mark, 16).Style(style.TextColor(s.ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(s.name).Style(style.FontSize(t.Rem(0.76)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(func() string { return num(s.n()) }).Style(style.FontSize(t.Rem(0.88)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
	})
	return root
}
