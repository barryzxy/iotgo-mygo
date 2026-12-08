package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Recently is a scrolling strip of recently viewed products.
func Recently(label string, products []Product, currency string) ui.Element {
	c := ui.Current()
	if label == "" || len(products) == 0 || currency == "" {
		panic(fmt.Sprintf("shop: Recently %q needs products and a currency", label))
	}
	for i, p := range products {
		validProduct("Recently", p)
		if p.Image == nil || slices.IndexFunc(products, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Recently %q product %q needs an image and a unique name", label, p.Name))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Must("history")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			kit.Chip(fmt.Sprint(len(products)), s.Palette.TextMuted)
		})
		strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(0, 0, t.Space(1), 0))
		strip.Children(func() {
			for i, p := range products {
				card := ui.Column().Style(s.Width(t.Space(28)), s.NoShrink(true), s.Gap(t.Space(1))).Key(p.Name)
				kit.Stagger(strip, card, i).Children(func() {
					ui.Image(p.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(1), s.Radius(t.Radius))
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.SingleLine(true))
					if p.Reviews > 0 {
						stars(p.Rating, t.Space(2.5))
					}
					money(p.Price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)))
				})
			}
		})
	})
	return root
}
