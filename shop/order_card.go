package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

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
	t := c.Theme()
	ink := stageInk(t, status)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Lift(kit.Press(ui.ButtonBase().Label(o.Open).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}))))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Background(root.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, 0.6*unit(root.Hovered())), ui.Snappy))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Border(1, root.AnimateColor("line", t.Border.Mix(t.Accent, 0.5*unit(root.Hovered())), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
				Children(func() { ui.Icon(icon.Must(stageGlyphs[status])).Size(18, 18) })
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(number).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(when.Format(o.Date)).Style(s.FontSize(t.Rem(0.75)))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				money(total, currency).Style(s.FontWeight(s.Bold))
				kit.Chip(names[status], ink)
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				for i, img := range o.Images[:min(4, len(o.Images))] {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					thumb(img, t.Space(10))
				}
				if n := len(o.Images) - 4; n > 0 {
					ui.Box().Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf(o.More, n)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
					})
				}
				if len(o.Images) == 0 {
					track(status)
				}
			})
			chev := ui.Icon(icon.Must("chevron-right")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			chev.Translate(t.Space(1)*chev.AnimateTo("nudge", unit(root.Hovered()), ui.Snappy), 0)
		})
		if len(o.Images) > 0 {
			track(status)
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if root.Clicked() && !*opened {
		*opened = true
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("OrderCard", "opened")
	}
	return root
}

// track is four segments, filled through the order's stage.
func track(status OrderStage) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
		for i := range 4 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			seg := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1)), s.Radius(999))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			seg.Background(seg.AnimateColor("fill", t.Border.Mix(stageInk(t, status), unit(OrderStage(i) <= status)), ui.Smooth))
		}
	})
}
