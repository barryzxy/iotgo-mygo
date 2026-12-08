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
	t := ui.Untrack(c.Theme)
	lead := t.Space(22)
	root := kit.Card().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(2), 0)).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Box().Style(style.Width(lead), style.NoShrink(true))
			for i, p := range products {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
					if p.Image != nil {
						ui.Image(p.Image).Fit(ui.Cover).Style(style.Width(style.Fill), style.AspectRatio(1.3), style.Radius(t.Radius))
					}
					if p.Brand != "" {
						kit.Muted(p.Brand).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
					}
					ui.Text(p.Name).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.9)), style.Width(style.Fill))
					if p.Reviews > 0 {
						ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
							stars(p.Rating, t.Space(2.5))
							kit.Numeric(fmt.Sprintf("(%d)", p.Reviews)).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
						})
					}
					price := money(p.Price, currency).Style(style.FontWeight(style.Bold))
					if i == cheapest && ties == 0 {
						price.Style(style.TextColor(style.Palette.Success))
					}
				}).Key(i)
			}
		})
		for i, s := range specs {
			same := !slices.ContainsFunc(s.Values, func(v string) bool { return v != s.Values[0] })
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(2), t.Space(3)), style.Background(style.Palette.Surface.Alpha(0.6*unit(i%2 == 0)))).Key(i)
			kit.Stagger(root, row, i).Children(func() {
				kit.Muted(s.Name).Style(style.FontSize(t.Rem(0.8)), style.Width(lead), style.NoShrink(true), style.Wrap(true))
				for j, v := range s.Values {
					cell := ui.Text(v).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.Basis(0), style.MinWidth(0)).Key(j)
					if same {
						cell.Style(style.TextColor(style.Palette.TextMuted))
					} else {
						cell.Style(style.FontWeight(style.Bold))
					}
				}
			})
		}
	})
	return root
}
