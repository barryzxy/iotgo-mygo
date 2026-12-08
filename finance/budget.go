package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BudgetItem is one category budget.
type BudgetItem struct {
	Category    string
	Used, Limit float64
}

// BudgetOptions word the card; Of takes used and limit.
type BudgetOptions struct{ Title, Left, Over, Of string }

// Budget shows category budgets with bars warming as they fill.
func Budget(rows []BudgetItem, currency string, o BudgetOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 || currency == "" {
		panic("finance: Budget needs rows and a currency")
	}
	for _, row := range rows {
		if row.Category == "" || row.Used < 0 || row.Limit <= 0 || !finite(row.Used) || !finite(row.Limit) {
			panic(fmt.Sprintf("finance: Budget row %q needs used of zero or more and a positive limit", row.Category))
		}
	}
	def(&o.Title, "Budgets")
	def(&o.Left, "%s left")
	def(&o.Over, "%s over")
	def(&o.Of, "%s of %s")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("piggy-bank", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, row := range rows {
				used := row.Used / row.Limit
				ink := s.Palette.Accent
				switch {
				case used > 1:
					ink = s.Palette.Danger
				case used >= 0.8:
					ink = s.Palette.Warning
				}
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Key(i)
				kit.Stagger(list, line, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
							ui.Text(row.Category).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							kit.Muted(fmt.Sprintf(o.Of, moneyText(row.Used, currency), moneyText(row.Limit, currency))).
								Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						})
						text, chip := o.Left, s.Palette.Success
						if used > 1 {
							text, chip = o.Over, s.Palette.Danger
						}
						kit.Chip(fmt.Sprintf(text, moneyText(abs(row.Limit-row.Used), currency)), chip)
					})
					bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
					// 条子从左长到比例是一次性入场：相位由绘制自算，长满就不再索要帧。
					grow := kit.Ramp(600*time.Millisecond, ui.EaseOut)
					part := float32(min(1, used))
					bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						if k := grow(p); k > 0 {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*part*k), H: r.H}, ink, 999)
						}
					}))
				})
			}
		})
	})
	return root
}
