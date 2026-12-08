package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeliveryOption is one delivery speed; a zero Price reads Free.
type DeliveryOption struct {
	Name, Date string
	Price      float64
}

// DeliveryOptions word free delivery.
type DeliveryOptions struct{ Free string }

// Delivery picks a speed from priced radio cards; cue Select.
func Delivery(label string, choices []DeliveryOption, currency string, selected *int, o DeliveryOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(choices) == 0 || currency == "" || selected == nil || *selected < 0 || *selected >= len(choices) {
		panic(fmt.Sprintf("shop: Delivery %q needs choices, a currency and a selection", label))
	}
	for i, ch := range choices {
		if ch.Name == "" || ch.Date == "" || ch.Price < 0 || !finite(ch.Price) ||
			slices.IndexFunc(choices, func(d DeliveryOption) bool { return d.Name == ch.Name }) != i {
			panic(fmt.Sprintf("shop: Delivery %q choice %q needs a unique name, a date and a price", label, ch.Name))
		}
	}
	def(&o.Free, "Free")
	t := ui.Untrack(c.Theme)
	// 选中的配送方式住信号，卡片底色/描边/单选点都随点击反应，并写回宿主的 *int。
	sel := ptrInt(selected)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(label)
	root.Children(func() {
		for i, ch := range choices {
			on := func() bool { return sel.Get() == i }
			b := kit.Press(ui.ButtonBase().Label(ch.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(on)).Key(ch.Name)
			hover := wireHover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				radio(on)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(ch.Name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
						ui.Icon(icon.Must("truck")).Style(s.Width(12), s.Height(12))
						ui.Text(ch.Date).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				// 每个选项的价格建件时即定，不随状态变，if 跑一次没问题。
				if ch.Price == 0 {
					kit.Chip(o.Free, s.Palette.Success)
				} else {
					money(ch.Price, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				}
			})
			b.OnClick(func() {
				if !on() {
					sel.Set(i)
					sound.Play(sound.Select)
					kit.Log("Delivery", "selected", "index", i)
				}
			})
		}
	})
	return root
}
