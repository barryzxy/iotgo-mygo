package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Must("history")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			kit.Chip(fmt.Sprint(len(products)), s.Palette.TextMuted)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(0, 0, t.Space(1), 0))
		strip.Children(func() {
			for i, p := range products {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				// TODO(mygo 1.0): .Width(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				card := ui.Column().Style(s.Width(t.Space(28)), s.NoShrink(true), s.Gap(t.Space(1)))
				kit.Stagger(strip, card, i).Children(func() {
					ui.Image(p.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(1), s.Radius(t.Radius))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.SingleLine(true))
					if p.Reviews > 0 {
						stars(p.Rating, t.Space(2.5))
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(p.Price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)))
				})
			}
		})
	})
	return root
}
