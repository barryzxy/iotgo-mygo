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
	looks := []struct {
		name, glyph string
		ink         s.Color
	}{{o.Added, "circle-plus", s.Palette.Success}, {o.Fixed, "bug", s.Palette.Danger}, {o.Changed, "wrench", s.Palette.Accent}}
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ink := s.Palette.Accent
			if *shipped {
				ink = s.Palette.Success
			}
			tile("rocket", ink)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(version).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				if o.Date != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Date).Style(s.FontSize(t.Rem(0.72)), s.SingleLine(true))
				}
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(*shipped)
			if *shipped {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Shipped, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				kit.Chip(o.Draft, s.Palette.Warning)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, item := range items {
				c.Key(i)
				look := looks[item.Kind]
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(look.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(t.Space(18)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(look.ink)).Children(func() {
						glyph(look.glyph, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(look.name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(item.Text).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
			name, mark := o.Ship, "rocket"
			if *shipped {
				name, mark = o.Shipped, "circle-check"
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Disabled(*shipped))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.Success, unit(*shipped)), ui.Snappy))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.TextColor(s.Palette.AccentText).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					c.Key(mark)
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph(mark, 16), s.Transform{Y: t.Space(1)}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !*shipped {
				*shipped = true
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("Release", "shipped", "notes", len(items))
			}
		})
	})
	return root
}
