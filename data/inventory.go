package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stock is a SKU, a name, a count and capacity.
type Stock struct {
	SKU, Name  string
	Count, Max int
}

// InventoryOptions tune an Inventory.
type InventoryOptions struct {
	// Low turns bars red; zero gives 0.2.
	Low float64
	// Of takes the count and capacity.
	Of string
}

// Inventory shows SKU rows with stock bars colored by level.
func Inventory(label string, stock []Stock, o InventoryOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(stock) == 0 || !finite64(o.Low) || o.Low < 0 || o.Low >= 0.5 {
		panic(fmt.Sprintf("data: Inventory %q needs stock and Low below 0.5", label))
	}
	var skus []string
	for _, s := range stock {
		if s.Max <= 0 || s.Count < 0 || s.Count > s.Max {
			panic(fmt.Sprintf("data: Inventory %q counts need 0 to a positive Max", label))
		}
		skus = append(skus, s.SKU)
	}
	unique("Inventory", label, skus)
	if o.Low == 0 {
		o.Low = 0.2
	}
	def(&o.Of, "%d / %d")
	t := c.Theme()
	root := frame(label).Dividers(style.Rule{Width: 1, Color: style.Palette.Border})
	return root.Children(func() {
		for _, s := range stock {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.SKU)
			frac := float64(s.Count) / float64(s.Max)
			ink := style.Palette.Success
			switch {
			case frac <= o.Low:
				ink = style.Palette.Danger
			case frac <= 2*o.Low:
				ink = style.Palette.Warning
			}
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			hovered(false).Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(theme.InsetRow.Pad())).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(s.SKU).Style(style.FontFeatures("tnum"), style.Width(t.Space(24)), style.NoShrink(true), style.SingleLine(true))
				ui.Text(s.Name).Style(style.Grow(1), style.SingleLine(true))
				// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(t.Space(36)), style.NoShrink(true)).Children(func() { bar(s.Name, float32(frac), ink) })
				// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Of, s.Count, s.Max)).Style(style.Width(t.Space(16)), style.NoShrink(true), style.TextAlign(style.End))
			})
		}
	})
}
