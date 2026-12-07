package shop

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StockOptions word stock states; Low may take the count.
type StockOptions struct{ In, Low, Out string }

// Stock is a colored pill: in stock, low or out.
func Stock(count int, o StockOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic(fmt.Sprintf("shop: Stock count %d must not be negative", count))
	}
	def(&o.In, "In stock")
	def(&o.Low, "Low stock")
	def(&o.Out, "Out of stock")
	t := c.Theme()
	text, ink := o.In, s.Palette.Success
	switch {
	case count == 0:
		text, ink = o.Out, s.Palette.Danger
	case count < 5:
		text, ink = o.Low, s.Palette.Warning
		if strings.Contains(o.Low, "%d") {
			text = fmt.Sprintf(o.Low, count)
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999)).Role(ui.RoleStatus).Label(text)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.9}, 0)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
	return root
}
