package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpsellOptions word the add buttons, "%s" taking the product name.
type UpsellOptions struct{ Add, Added string }

// Upsell is a row of related products; cue Pop.
func Upsell(label string, products []Product, currency string, added *[]bool, o UpsellOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(products) == 0 || currency == "" || added == nil || len(*added) != len(products) {
		panic(fmt.Sprintf("shop: Upsell %q needs products, a currency and one added flag each", label))
	}
	for i, p := range products {
		validProduct("Upsell", p)
		if p.Image == nil || slices.IndexFunc(products, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Upsell %q product %q needs an image and a unique name", label, p.Name))
		}
	}
	def(&o.Add, "Add %s")
	def(&o.Added, "Added %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			ui.Icon(icon.Must("sparkles")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
			ui.Text(label).Style(style.FontWeight(style.Bold), style.NoShrink(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)))
		row.Children(func() {
			for i, p := range products {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				on := (*added)[i]
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				card := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(0, 0, t.Space(2), 0), style.Radius(t.Radius), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border))
				var b ui.Element
				kit.Stagger(row, card, i).Children(func() {
					ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill)).Children(func() {
						ui.Image(p.Image).Fit(ui.Cover).Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.AspectRatio(1))
						name := fmt.Sprintf(o.Add, p.Name)
						if on {
							name = fmt.Sprintf(o.Added, p.Name)
						}
						// TODO(mygo 1.0): .Margin(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b = kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.End), style.JustifySelf(style.End), style.Margin(t.Space(1.5)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.12)}), style.TextColor(style.Palette.
							AccentText)).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Checked(on).Disabled(p.Stock == 0),
						)
						b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Success, unit(on)) }, ui.Snappy).Get))
						pop := max(0, b.AnimateTo("pop", unit(on), ui.Bouncy))
						s := 1 + 0.8*pop*(1-pop)
						b.Children(func() {
							glyph := "plus"
							if on {
								glyph = "check"
							}
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.ScaleX(s), style.ScaleY(s)).ContentTransition(ui.ContentTransition{})
						})
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(style.FontSize(t.Rem(0.8)), style.Padding(0, t.Space(2)), style.Width(style.Fill), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(p.Price, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.Padding(0, t.Space(2)))
				})
				b.OnClick(func() {
					if !on && p.Stock > 0 {
						(*added)[i] = true
						root.SetChanged()
						sound.Play(sound.Pop)
						kit.Log("Upsell", "added", "index", i)
					}
				})
			}
		})
	})
	return root
}
