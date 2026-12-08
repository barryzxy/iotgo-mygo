package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderCardOptions word the card; Images show up to four items.
type OrderCardOptions struct {
	Open                               string
	Placed, Packed, Shipped, Delivered string
	// Date lays out the order date; More counts hidden images.
	Date, More string
	Images     []*ui.Bitmap
}

// OrderCard shows number, date, total and status; cue Tap.
func OrderCard(number string, when time.Time, total float64, currency string, status OrderStage, opened *bool, o OrderCardOptions) ui.Element {
	c := ui.Current()
	if number == "" || total < 0 || !finite(total) || currency == "" || status > Delivered || opened == nil {
		panic(fmt.Sprintf("shop: OrderCard %q needs a total, currency, known status and bound state", number))
	}
	for _, img := range o.Images {
		if img == nil {
			panic(fmt.Sprintf("shop: OrderCard %q images must not be nil", number))
		}
	}
	def(&o.Open, "View order")
	def(&o.Date, "Jan 2, 2006")
	def(&o.More, "+%d")
	names := stageNames(&OrderStatusOptions{Placed: o.Placed, Packed: o.Packed, Shipped: o.Shipped, Delivered: o.Delivered})
	t := ui.Untrack(c.Theme)
	ink := stageInk(t, status)
	root := kit.Lift(kit.Press(ui.ButtonBase().Label(o.Open).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}))))
	hover := wireHover(root)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.6*unit(hover.Get())) }, ui.Snappy).Get))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, 0.5*unit(hover.Get())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
				Children(func() { ui.Icon(icon.Must(stageGlyphs[status])).Style(s.Width(18), s.Height(18)) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(number).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				kit.Muted(when.Format(o.Date)).Style(s.FontSize(t.Rem(0.75)))
			})
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				money(total, currency).Style(s.FontWeight(s.Bold))
				kit.Chip(names[status], ink)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				for i, img := range o.Images[:min(4, len(o.Images))] {
					thumb(img, t.Space(10)).Key(i)
				}
				if n := len(o.Images) - 4; n > 0 {
					ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Children(func() {
						kit.Numeric(fmt.Sprintf(o.More, n)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
					})
				}
				if len(o.Images) == 0 {
					track(status)
				}
			})
			chev := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// 箭头随悬停右移：s.Translate 只收常量，位移动画改走 s.X 读动画值。
			nudge := ui.AnimateTo(func() float32 { return unit(hover.Get()) }, ui.Snappy)
			chev.Style(s.X(func() float32 { return t.Space(1) * nudge.Get() }))
		})
		if len(o.Images) > 0 {
			track(status)
		}
	})
	root.OnClick(func() {
		if !*opened {
			*opened = true
			sound.Play(sound.Tap)
			kit.Log("OrderCard", "opened")
		}
	})
	return root
}

// track is four segments, filled through the order's stage.
func track(status OrderStage) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
		for i := range 4 {
			seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1)), s.Radius(999)).Key(i)
			seg.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(stageInk(t, status), unit(OrderStage(i) <= status)) }, ui.Smooth).Get))
		}
	})
}
