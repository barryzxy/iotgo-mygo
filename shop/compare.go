package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompareSpec is one specification row across products.
type CompareSpec struct {
	Name   string
	Values []string
}

// Compare shows products side by side; differing specs are bold.
func Compare(products []Product, specs []CompareSpec, currency string) ui.Element {
	c := ui.Current()
	if len(products) < 2 || len(products) > 3 || currency == "" {
		panic(fmt.Sprintf("shop: Compare needs two or three products and a currency, got %d", len(products)))
	}
	cheapest, ties := 0, 0
	for i, p := range products {
		validProduct("Compare", p)
		switch {
		case p.Price < products[cheapest].Price:
			cheapest, ties = i, 0
		case i != cheapest && p.Price == products[cheapest].Price:
			ties++
		}
	}
	for _, s := range specs {
		if s.Name == "" || len(s.Values) != len(products) {
			panic(fmt.Sprintf("shop: Compare spec %q needs one value per product", s.Name))
		}
	}
	t := c.Theme()
	lead := t.Space(22)
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(2), 0)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Width(lead) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(lead), style.NoShrink(true))
			for i, p := range products {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
					if p.Image != nil {
						ui.Image(p.Image).Fit(ui.Cover).Style(style.Width(style.Fill), style.AspectRatio(1.3), style.Radius(t.Radius))
					}
					if p.Brand != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Brand).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.9)), style.Width(style.Fill))
					if p.Reviews > 0 {
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
							stars(p.Rating, t.Space(2.5))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(fmt.Sprintf("(%d)", p.Reviews)).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
						})
					}
					price := money(p.Price, currency).Style(style.FontWeight(style.Bold))
					if i == cheapest && ties == 0 {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						price.TextColor(style.Palette.Success)
					}
				})
			}
		})
		for i, s := range specs {
			c.Key(i)
			same := !slices.ContainsFunc(s.Values, func(v string) bool { return v != s.Values[0] })
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Palette.Surface.Alpha(0.6 * unit(i%2 == 0))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(2), t.Space(3)), style.Background(style.Palette.Surface.Alpha(0.6*unit(i%2 == 0))))
			kit.Stagger(root, row, i).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(lead) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(s.Name).Style(style.FontSize(t.Rem(0.8)), style.Width(lead), style.NoShrink(true), style.Wrap(true))
				for j, v := range s.Values {
					c.Key(j)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Text(v).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.Basis(0), style.MinWidth(0))
					if same {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						cell.TextColor(style.Palette.TextMuted)
					} else {
						// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
						cell.Bold()
					}
				}
			})
		}
	})
	return root
}
