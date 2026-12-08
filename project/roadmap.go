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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		n := 0
		for _, quarter := range quarters {
			now := quarter.Label == o.Current
			col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(quarter.Label)
			col.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(0.5).Mix(s.Palette.Accent.Alpha(0.08), unit(now)) }, ui.Snappy).Get))
			col.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Border.Alpha(0).Mix(s.Palette.Accent.Alpha(0.4), unit(now)) }, ui.Snappy).Get))
			col.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Text(quarter.Label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(now)) }, ui.Snappy).Get), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if now {
						kit.Chip(o.Now, s.Palette.Accent)
					} else {
						kit.Chip(fmt.Sprint(len(quarter.Items)), s.Palette.TextMuted)
					}
				})
				items := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				items.Children(func() {
					for _, item := range quarter.Items {
						ink := labelInk(t, item)
						tile := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Stretch), s.Padding(t.Space(2)))).Key(item)
						kit.Stagger(root, tile, n).Children(func() {
							ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Radius(999), s.Background(ink))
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
