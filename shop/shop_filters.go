package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShopFiltersOptions are the filter copy and price range.
type ShopFiltersOptions struct {
	Title, Price, Brands, Rating string
	// Stars names a rating row; Up follows its stars.
	Stars, Up      string
	Currency       string
	Min, Max, Step float64
}

// ShopFilters edits price, brands and a minimum rating; cue Toggle.
func ShopFilters(low, high *float64, brands []string, chosen *[]bool, rating *int, o ShopFiltersOptions) ui.Element {
	c := ui.Current()
	if low == nil || high == nil || len(brands) == 0 || chosen == nil || len(*chosen) != len(brands) || rating == nil || *rating < 0 || *rating > 4 {
		panic(fmt.Sprintf("shop: ShopFilters needs bound filters, one flag per brand and a rating in 0..4, got %d brands", len(brands)))
	}
	def(&o.Title, "Filters")
	def(&o.Price, "Price")
	def(&o.Brands, "Brands")
	def(&o.Rating, "Rating")
	def(&o.Stars, "%d stars")
	def(&o.Up, "& up")
	def(&o.Currency, "USD")
	if o.Min == 0 && o.Max == 0 {
		o.Min, o.Max, o.Step = 0, 1000, 10
	}
	active := 0
	for _, on := range *chosen {
		active += int(unit(on))
	}
	active += int(unit(*rating > 0)) + int(unit(*low > o.Min || *high < o.Max))
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	section := func(title string, last bool, body func()) {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(!last))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border.Alpha(unit(!last))), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			body()
		})
	}
	root.Children(func() {
		kit.CardHead("sliders-horizontal", o.Title, func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("active")
			kit.Chip(fmt.Sprint(active), s.Palette.Accent).Style(ui.LiveOpacity(unit(active > 0)))
		})
		section(o.Price, false, func() {
			slider := choice.RangeSlider(o.Price, low, high, o.Min, o.Max, o.Step, choice.RangeSliderOptions{})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if slider.Changed() {
				root.SetChanged()
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(moneyText(*low, o.Currency) + " – " + moneyText(*high, o.Currency)).Style(s.FontSize(t.Rem(0.8))).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		section(o.Brands, false, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				for i, brand := range brands {
					if brand == "" || slices.Index(brands, brand) != i {
						panic(fmt.Sprintf("shop: ShopFilters brand %q must be unique text", brand))
					}
					c.Key(brand)
					on := (*chosen)[i]
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(brand).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
					b.Children(func() {
						checkbox(on)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(brand).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
					// TODO(mygo 1.0): this handler changes (*chosen)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*chosen)[i] = !on
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("ShopFilters", "brand", "index", i, "chosen", !on)
					})
				}
			})
		})
		section(o.Rating, true, func() {
			for n := 4; n >= 1; n-- {
				c.Key(n)
				on := *rating == n
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Stars, n)).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				b.Children(func() {
					radio(on)
					stars(float64(n), t.Space(3.5))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Up).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
				// TODO(mygo 1.0): this handler changes *rating, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*rating = n
					if on {
						*rating = 0
					}
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ShopFilters", "rating", "value", *rating)
				})
			}
		})
	})
	return root
}
