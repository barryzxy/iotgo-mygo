package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Quarter is one roadmap quarter and initiatives.
type Quarter struct {
	Label string
	Items []string
}

// RoadmapOptions mark the Current quarter with Now.
type RoadmapOptions struct{ Current, Now string }

// Roadmap shows quarters with initiatives.
func Roadmap(quarters []Quarter, o RoadmapOptions) ui.Element {
	c := ui.Current()
	if len(quarters) == 0 {
		panic("project: Roadmap needs quarters")
	}
	labels := make([]string, len(quarters))
	for i, quarter := range quarters {
		if len(quarter.Items) == 0 {
			panic(fmt.Sprintf("project: Roadmap quarter %q needs initiatives", quarter.Label))
		}
		unique("Roadmap", quarter.Items)
		labels[i] = quarter.Label
	}
	unique("Roadmap", labels)
	def(&o.Now, "Now")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		n := 0
		for _, quarter := range quarters {
			now := quarter.Label == o.Current
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(quarter.Label)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)), s.Radius(t.Radius))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			col.Background(col.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.5).Mix(s.Palette.Accent.Alpha(0.08), unit(now)), ui.Snappy))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			col.Border(1, col.AnimateColor("line", s.Palette.Border.Alpha(0).Mix(s.Palette.Accent.Alpha(0.4), unit(now)), ui.Snappy))
			col.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(col.AnimateColor("ink", t.Text.Mix(t.Accent, unit(now)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(quarter.Label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(col.AnimateColor("ink", t.Text.Mix(t.Accent, unit(now)), ui.Snappy)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if now {
						kit.Chip(o.Now, s.Palette.Accent)
					} else {
						kit.Chip(fmt.Sprint(len(quarter.Items)), s.Palette.TextMuted)
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				items := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				items.Children(func() {
					for _, item := range quarter.Items {
						ink := labelInk(t, item)
						c.Key(item)
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						tile := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Stretch), s.Padding(t.Space(2))))
						kit.Stagger(root, tile, n).Children(func() {
							// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(item).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
						})
						n++
					}
				})
			})
		}
	})
	return root
}
