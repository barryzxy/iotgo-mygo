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

// ReturnsOptions word the reason heading.
type ReturnsOptions struct{ Reason string }

// Returns picks an item and a reason chip; cue Select.
func Returns(items []Product, currency string, reasons []string, selected *int, reason *string, o ReturnsOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || currency == "" || len(reasons) == 0 || selected == nil || reason == nil || *selected < -1 || *selected >= len(items) {
		panic("shop: Returns needs items, a currency, reasons, an item or -1 and a reason")
	}
	for i, p := range items {
		validProduct("Returns", p)
		if slices.IndexFunc(items, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Returns item %q must be unique", p.Name))
		}
	}
	for i, r := range reasons {
		if r == "" || slices.Index(reasons, r) != i {
			panic(fmt.Sprintf("shop: Returns reason %q must be unique text", r))
		}
	}
	if *reason != "" && !slices.Contains(reasons, *reason) {
		panic(fmt.Sprintf("shop: Returns reason %q is not offered", *reason))
	}
	def(&o.Reason, "Reason for return")
	t := ui.Untrack(c.Theme)
	// 选中项与原因住信号：脸随 sel/reason 反应式换底色、边框与勾。
	sel := ptrInt(selected)
	reasonSig := ptrString(reason)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Vertical)
		list.Children(func() {
			for i, p := range items {
				on := func() bool { return sel.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(p.Name)
				hov := wireHover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hov.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					radio(on)
					thumb(p.Image, t.Space(11))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						money(p.Price, currency).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
					})
				})
				b.OnClick(func() {
					if sel.Peek() != i {
						sel.Set(i)
						sound.Play(sound.Select)
						kit.Log("Returns", "selected", "index", i)
					}
				})
			}
		})
		ui.Text(o.Reason).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			for i, r := range reasons {
				on := func() bool { return reasonSig.Get() == r }
				b := kit.Press(ui.ButtonBase().Label(r).Style(s.Radius(999)).Checked(on)).Key(r)
				hov := wireHover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hov.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5))).Children(func() {
						// 勾只在选中时出现，随 reason 信号增删，用 ui.Show。
						ui.Show(on, func() {
							kit.Arrive(ui.Icon(icon.Must("check")).Style(s.Width(12), s.Height(12)), s.Transform{Scale: 0.4}, 0)
						})
						ui.Text(r).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(t.Space(60)))
					})
				})
				b.OnClick(func() {
					if reasonSig.Peek() != r {
						reasonSig.Set(r)
						sound.Play(sound.Select)
						kit.Log("Returns", "reason", "index", i)
					}
				})
			}
		})
	})
	return root
}
