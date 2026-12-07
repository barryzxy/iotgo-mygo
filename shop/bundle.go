package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BundleOptions word the total; Off is saved from two items.
type BundleOptions struct {
	Title, Total, Save string
	Off                float64
}

// Bundle picks items for a bundle price; cue Toggle.
func Bundle(items []Product, selected *[]bool, currency string, o BundleOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || selected == nil || len(*selected) != len(items) || currency == "" || !(o.Off >= 0 && o.Off < 1) {
		panic(fmt.Sprintf("shop: Bundle needs items, one flag each, a currency and Off in [0,1), got %v", o.Off))
	}
	for i, p := range items {
		validProduct("Bundle", p)
		if slices.IndexFunc(items, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Bundle product %q must be unique", p.Name))
		}
	}
	def(&o.Title, "Frequently bought together")
	def(&o.Total, "Bundle price")
	def(&o.Save, "Save %s")
	sum, n := 0.0, 0
	for i, p := range items {
		if (*selected)[i] {
			sum += p.Price
			n++
		}
	}
	off := 0.0
	if n >= 2 {
		off = o.Off
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Text(o.Title).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			for i, p := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				if i > 0 {
					ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
				}
				img := thumb(p.Image, t.Space(14))
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				img.Style(ui.LiveOpacity(img.AnimateTo("dim", 0.35+0.65*unit((*selected)[i]), ui.Snappy)))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
		list.Children(func() {
			for i, p := range items {
				c.Key(p.Name)
				on := (*selected)[i]
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					checkbox(on)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(p.Price, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				// TODO(mygo 1.0): this handler changes (*selected)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					(*selected)[i] = !on
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Bundle", "toggled", "index", i, "selected", !on)
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			if off > 0 {
				kit.Chip(fmt.Sprintf(o.Save, moneyText(sum*off, currency)), s.Palette.Success)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(sum, currency).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true), s.NoShrink(true))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			money(sum*(1-off), currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
