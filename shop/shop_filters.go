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
	t := ui.Untrack(c.Theme)
	// chosen/rating 住信号并写回宿主指针：复选/单选脸与勾选随信号变。
	chosenSig := ptrBoolSlice(chosen)
	ratingSig := ptrInt(rating)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	section := func(title string, last bool, body func()) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border.Alpha(unit(!last))), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			body()
		})
	}
	root.Children(func() {
		kit.CardHead("sliders-horizontal", o.Title, func() {
			kit.Chip(fmt.Sprint(active), s.Palette.Accent).Style(ui.LiveOpacity(unit(active > 0))).Key("active")
		})
		section(o.Price, false, func() {
			choice.RangeSlider(o.Price, low, high, o.Min, o.Max, o.Step, choice.RangeSliderOptions{})
			kit.Muted(moneyText(*low, o.Currency) + " – " + moneyText(*high, o.Currency)).Style(s.FontSize(t.Rem(0.8))).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		section(o.Brands, false, func() {
			ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				for i, brand := range brands {
					if brand == "" || slices.Index(brands, brand) != i {
						panic(fmt.Sprintf("shop: ShopFilters brand %q must be unique text", brand))
					}
					on := func() bool { return chosenSig.Get()[i] }
					b := kit.Press(ui.ButtonBase().Label(brand).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on)).Key(brand)
					hov := wireHover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(hov.Get())) }, ui.Snappy).Get))
					b.Children(func() {
						checkbox(on)
						ui.Text(brand).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
					b.OnClick(func() {
						flags := slices.Clone(chosenSig.Peek())
						flags[i] = !flags[i]
						chosenSig.Set(flags)
						sound.Play(sound.Toggle)
						kit.Log("ShopFilters", "brand", "index", i, "chosen", flags[i])
					})
				}
			})
		})
		section(o.Rating, true, func() {
			for n := 4; n >= 1; n-- {
				on := func() bool { return ratingSig.Get() == n }
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Stars, n)).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on)).Key(n)
				hov := wireHover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(hov.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
				}, ui.Snappy).Get))
				b.Children(func() {
					radio(on)
					stars(float64(n), t.Space(3.5))
					kit.Muted(o.Up).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
				b.OnClick(func() {
					next := n
					if ratingSig.Peek() == n {
						next = 0
					}
					ratingSig.Set(next)
					sound.Play(sound.Toggle)
					kit.Log("ShopFilters", "rating", "value", next)
				})
			}
		})
	})
	return root
}
