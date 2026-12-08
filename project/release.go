package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReleaseKind sorts a release note.
type ReleaseKind uint8

const (
	ReleaseAdded ReleaseKind = iota
	ReleaseFixed
	ReleaseChanged
)

// ReleaseItem is one release note.
type ReleaseItem struct {
	Kind ReleaseKind
	Text string
}

// ReleaseOptions word the card; Date is optional.
type ReleaseOptions struct{ Ship, Shipped, Draft, Date, Added, Fixed, Changed string }

// Release shows version notes and ship; cue Success.
func Release(version string, items []ReleaseItem, shipped *bool, o ReleaseOptions) ui.Element {
	c := ui.Current()
	if version == "" || len(items) == 0 || shipped == nil {
		panic(fmt.Sprintf("project: Release %q needs notes and state", version))
	}
	for i, item := range items {
		if item.Text == "" || item.Kind > ReleaseChanged {
			panic(fmt.Sprintf("project: Release %q note %d is invalid", version, i))
		}
	}
	def(&o.Ship, "Ship")
	def(&o.Shipped, "Shipped")
	def(&o.Draft, "Draft")
	def(&o.Added, "Added")
	def(&o.Fixed, "Fixed")
	def(&o.Changed, "Changed")
	t := c.Theme()
	// 出货状态是本卡唯一的可变值：把宿主指针映成信号，出货章、按钮脸和
	// 禁用态都读同一份，点一下全卡自己换过来，不必重装配整张卡。
	shippedSig := ptrBool(shipped)
	looks := []struct {
		name, glyph string
		ink         s.Color
	}{{o.Added, "circle-plus", s.Palette.Success}, {o.Fixed, "bug", s.Palette.Danger}, {o.Changed, "wrench", s.Palette.Accent}}
	root := card()
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			rocketInk := ui.AnimateColorTo(func() s.Color {
				return s.Palette.Accent.Mix(s.Palette.Success, unit(shippedSig.Get()))
			}, ui.Snappy)
			tile("rocket", s.Palette.Accent).Style(s.Background(func() s.Color { return rocketInk.Get().Alpha(0.12) }), s.TextColor(rocketInk.Get))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(version).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				if o.Date != "" {
					kit.Muted(o.Date).Style(s.FontSize(t.Rem(0.72)), s.SingleLine(true))
				}
			})
			// 草稿/出货是结构切换：Show 读信号，换了就自己换那一颗章。
			ui.Show(func() bool { return shippedSig.Get() }, func() {
				kit.Arrive(kit.Chip(o.Shipped, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			}, func() {
				kit.Chip(o.Draft, s.Palette.Warning)
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, item := range items {
				look := looks[item.Kind]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Key(i)

				kit.Stagger(list, row, i).Children(func() {
					ui.Row().Style(s.Width(t.Space(18)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(look.ink)).Children(func() {
						glyph(look.glyph, 14)
						ui.Text(look.name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
					})
					ui.Text(item.Text).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			b := kit.Press(ui.ButtonBase().Label(o.Ship).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Disabled(func() bool { return shippedSig.Get() }))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(bHot.Get())).Mix(t.Success, unit(shippedSig.Get()))
			}, ui.Snappy).Get))
			b.Style(s.TextColor(s.Palette.AccentText)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// 图标与字样都跟着出货状态换：各用一次 Show，别在装配时定死。
					ui.Show(func() bool { return shippedSig.Get() }, func() {
						kit.Arrive(glyph("circle-check", 16), s.Transform{Y: t.Space(1)}, 0)
					}, func() {
						kit.Arrive(glyph("rocket", 16), s.Transform{Y: t.Space(1)}, 0)
					})
					ui.Show(func() bool { return shippedSig.Get() }, func() {
						ui.Text(o.Shipped).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					}, func() {
						ui.Text(o.Ship).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
			})
			b.OnClick(func() {
				if !shippedSig.Peek() {
					shippedSig.Set(true)

					sound.Play(sound.Success)
					kit.Log("Release", "shipped", "notes", len(items))
				}
			})
		})
	})
	return root
}
