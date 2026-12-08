package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavingsGoalOptions word the card; Icon is a Lucide name.
type SavingsGoalOptions struct{ Icon, Target, Of, Left, Reached string }

// SavingsGoal shows saved progress toward a target date.
func SavingsGoal(name string, saved, target float64, date, currency string, o SavingsGoalOptions) ui.Element {
	c := ui.Current()
	if name == "" || saved < 0 || target <= 0 || !finite(saved) || !finite(target) || date == "" || currency == "" {
		panic(fmt.Sprintf("finance: SavingsGoal %q needs saved of zero or more, a positive target and a date", name))
	}
	def(&o.Icon, "piggy-bank")
	def(&o.Target, "Target %s")
	def(&o.Of, "of %s")
	def(&o.Left, "%s to go")
	def(&o.Reached, "Goal reached")
	share := min(1, saved/target)
	done := saved >= target
	t := ui.Untrack(c.Theme)
	ink := t.Accent.Mix(t.Success, unit(done))
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, ink)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must("calendar")).Style(s.Width(12), s.Height(12))
					kit.Muted(fmt.Sprintf(o.Target, date)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
			kit.Numeric(fmt.Sprintf("%.0f%%", 100*share)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.TextColor(ink), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.End)).Children(func() {
			money(saved, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			kit.Muted(fmt.Sprintf(o.Of, moneyText(target, currency))).Style(s.FontSize(t.Rem(0.8)), s.Padding(0, 0, t.Space(0.5), 0), s.NoShrink(true))
		})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2.5)), s.Radius(999), s.Background(s.Palette.Surface))
		// 进度条从 0 涨到已存比例：比例装配时就定了，动画只是入场那一段。
		fill := ui.AnimateTo(func() float32 { return float32(share) }, ui.Smooth)
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if k := fill.Get(); k > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*k), H: r.H}, ink, 999)
			}
		}))
		if done {
			kit.Arrive(kit.Chip(o.Reached, s.Palette.Success).Style(s.AlignSelf(s.Start)), s.Transform{Scale: 0.8}, 0).Key("reached")
		} else {
			kit.Muted(fmt.Sprintf(o.Left, moneyText(target-saved, currency))).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true}).Key("left")
		}
	})
	return root
}
