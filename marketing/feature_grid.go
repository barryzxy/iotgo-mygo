package marketing

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is an icon, a title and a line.
type Feature struct{ Icon, Title, Text string }

// FeatureGridOptions word the grid; zero Columns is two.
type FeatureGridOptions struct {
	Title, Text string
	Columns     int
}

// FeatureGrid lays features out in a grid; they stagger in.
func FeatureGrid(features []Feature, o FeatureGridOptions) ui.Element {
	c := ui.Current()
	if o.Columns == 0 {
		o.Columns = 2
	}
	if len(features) == 0 || o.Columns < 1 || o.Columns > 4 {
		panic(fmt.Sprintf("marketing: FeatureGrid %q needs features and 1 to 4 columns", o.Title))
	}
	titles := make([]string, len(features))
	for i, f := range features {
		if f.Icon == "" {
			panic(fmt.Sprintf("marketing: FeatureGrid feature %q needs an icon", f.Title))
		}
		titles[i] = f.Title
	}
	unique("FeatureGrid", titles)
	t := c.Theme()
	inks := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, f := range features {
				cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5)).Key(strconv.Quote(f.Title))
				cellHot := kit.
					Hover(cell)

				cell.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					return t.Border.Mix(inks[i%4], 0.5*unit(cellHot.Get()))
				}, ui.Snappy).Get))
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(inks[i%4], 0.04*unit(cellHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(grid, cell, i).Children(func() {
					tile(f.Icon, inks[i%4], t.Space(10))
					ui.Text(f.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0))
					kit.Muted(f.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
				})
			}
		})
	})
	return root
}
