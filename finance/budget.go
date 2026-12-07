package finance

import (
	"fmt"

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
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("piggy-bank", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, row := range rows {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				used := row.Used / row.Limit
				ink := s.Palette.Accent
				switch {
				case used > 1:
					ink = s.Palette.Danger
				case used >= 0.8:
					ink = s.Palette.Warning
				}
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(list, line, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(row.Category).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Of, moneyText(row.Used, currency), moneyText(row.Limit, currency))).
								Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						})
						text, chip := o.Left, s.Palette.Success
						if used > 1 {
							text, chip = o.Over, s.Palette.Danger
						}
						kit.Chip(fmt.Sprintf(text, moneyText(abs(row.Limit-row.Used), currency)), chip)
					})
					// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(2)), s.Radius(999), s.Background(s.Palette.Surface))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					fill := bar.AnimateTo("used", float32(min(1, used)), ui.Smooth)
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					tint := bar.AnimateColor("ink", ink, ui.Snappy)
					bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
						if fill > 0 {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*fill), H: r.H}, tint, 999)
						}
					}))
				})
			}
		})
	})
	return root
}
