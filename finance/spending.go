package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spend is one category's spending.
type Spend struct {
	Category string
	Amount   float64
}

// SpendingOptions word the card.
type SpendingOptions struct{ Title string }

// Spending shows a split bar and each category's share.
func Spending(rows []Spend, currency string, o SpendingOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 || currency == "" {
		panic("finance: Spending needs rows and a currency")
	}
	total := 0.0
	for _, row := range rows {
		if row.Category == "" || row.Amount < 0 || !finite(row.Amount) {
			panic(fmt.Sprintf("finance: Spending row %q needs a finite amount of zero or more", row.Category))
		}
		total += row.Amount
	}
	if !finite(total) {
		panic("finance: Spending total overflows")
	}
	def(&o.Title, "Spending")
	share := func(v float64) float64 {
		if total == 0 {
			return 0
		}
		return v / total
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("chart-pie", o.Title, func() { money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(3)), s.Radius(999), s.Background(s.Palette.Surface))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := bar.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x, gap := r.X, t.Space(0.5)
				for i, row := range rows {
					w := r.W * float32(share(row.Amount)) * grow
					if w > gap {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: w - gap, H: r.H}, palette(t, i), 0)
					}
					x += w
				}
			}))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			list.Children(func() {
				for i, row := range rows {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
					kit.Stagger(list, line, i).Children(func() {
						// TODO(mygo 1.0): .Background(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(palette(t, i)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(row.Category).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*share(row.Amount))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(row.Amount, currency).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
