// Package shop holds storefront components.
package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Product is one sellable product.
type Product struct {
	Name, Brand string
	Price       float64
	// OldPrice is the price before a sale, 0 without one.
	OldPrice float64
	Stock    int
	Image    *ui.Bitmap
	// Rating is the mean of Reviews ratings, 0 with none.
	Rating  float64
	Reviews int
}

// CartItem is a product and its quantity.
type CartItem struct {
	Product  Product
	Quantity int
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validProduct(component string, p Product) {
	if p.Name == "" || p.Price < 0 || p.OldPrice != 0 && p.OldPrice < p.Price || !finite(p.Price) || !finite(p.OldPrice) || p.Stock < 0 ||
		!(p.Rating >= 0 && p.Rating <= 5) || p.Reviews < 0 || p.Rating > 0 && p.Reviews == 0 {
		panic(fmt.Sprintf("shop: %s product %q needs prices, stock and a rating in [0,5] with reviews", component, p.Name))
	}
}

// stars draws five stars, rating of them filled warm.
func stars(rating float64, side float32) ui.Element {
	if !(rating >= 0 && rating <= 5) {
		panic(fmt.Sprintf("shop: stars need a rating in [0,5], got %v", rating))
	}

	gap := side * 0.15
	box := ui.Box().Style(style.Width(5*side+4*gap), style.Height(side)).Style(style.NoShrink(true))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	fill := box.AnimateTo("rating", float32(rating), ui.Smooth)
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		row := func(ink style.Color) {
			for i := range 5 {
				var path ui.Path
				starPath(&path, r.X+float32(i)*(side+gap)+side/2, r.Y+side/2, side/2)
				p.FillPath(&path, ink)
			}
		}
		row(style.Palette.Border)
		whole := float32(int(fill))
		w := whole*(side+gap) + (fill-whole)*side
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, 0, func() { row(style.Palette.Warning) })
	}))
}

// starPath traces a five-point star around (x, y).
func starPath(p *ui.Path, x, y, radius float32) {
	for i := range 10 {
		rr := radius
		if i%2 == 1 {
			rr = radius * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	p.Close()
}

// stepper is a minus, count, plus pill; callers play cues.
func stepper(qty, maxQty int, less, more string) (dec, inc ui.Element) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		side := func(name, glyph string, off bool) ui.Element {
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(7)), style.Height(t.Space(7))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999))).Disabled(off)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
			return b.Children(func() {
				ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx))
			})
		}
		dec = side(less, "minus", qty <= 1)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprint(qty)).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MinWidth(t.Space(5)), style.TextAlign(style.Center)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		inc = side(more, "plus", qty >= maxQty)
	})
	return dec, inc
}

func money(value float64, currency string) ui.Element {
	if currency == "" || value < 0 || !finite(value) {
		panic("shop: money needs a currency and nonnegative value")
	}
	return typography.Money(value, currency)
}

func signedMoney(value float64, currency string) ui.Element {
	if currency == "" || !finite(value) {
		panic("shop: money needs a currency and finite value")
	}
	return typography.Money(value, currency)
}

func moneyText(value float64, currency string) string {
	c := ui.Current()
	if currency == "" || value < 0 || !finite(value) {
		panic("shop: money needs a currency and nonnegative value")
	}
	o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
	return currency + " " + i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), value, o)
}

func addButton(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius), style.TextColor(style.Palette.AccentText)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	return b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(b.Hovered())) }, ui.Snappy).Get))
}

// radio is a ring whose dot pops in when on.
func radio(on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	ring := ui.Box().Style(style.Width(t.Space(4.5)), style.Height(t.Space(4.5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	ring.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	return ring.Children(func() {
		dot := ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.Radius(999), style.Background(style.Palette.Accent))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		s := max(0, dot.AnimateTo("dot", unit(on), ui.Bouncy))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		dot.Style(style.ScaleX(s), style.ScaleY(s))
	})
}

// thumb is a square product image or a package tile.
func thumb(img *ui.Bitmap, side float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if img == nil {
		return ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.TextColor(style.Palette.TextMuted)).
			Children(func() {
				ui.Icon(icon.Must("package")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			})
	}
	return ui.Image(img).Fit(ui.Cover).Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Radius(t.Radius))
}

// checkbox is a square that fills and pops a check.
func checkbox(on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(t.Space(4.5)), style.Height(t.Space(4.5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Space(1)), style.TextColor(style.Palette.AccentText))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.Accent.Alpha(unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	box.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	s := max(0, box.AnimateTo("check", unit(on), ui.Bouncy))
	return box.Children(func() {
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Icon(icon.Must("check")).Style(style.Width(12), style.Height(12)).Style(style.ScaleX(s), style.ScaleY(s))
	})
}
