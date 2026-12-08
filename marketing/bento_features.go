package marketing

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bento is one tile; Wide spans two columns.
type Bento struct {
	Icon, Title, Text string
	Wide              bool
	Media             *ui.Bitmap
}

// BentoFeaturesOptions word the section.
type BentoFeaturesOptions struct{ Title, Text string }

// BentoFeatures lays features out in tiles of two widths.
func BentoFeatures(tiles []Bento, o BentoFeaturesOptions) ui.Element {
	c := ui.Current()
	if len(tiles) == 0 {
		panic(fmt.Sprintf("marketing: BentoFeatures %q needs tiles", o.Title))
	}
	titles := make([]string, len(tiles))
	for i, b := range tiles {
		if b.Icon == "" {
			panic(fmt.Sprintf("marketing: BentoFeatures tile %q needs an icon", b.Title))
		}
		titles[i] = b.Title
	}
	unique("BentoFeatures", titles)
	t := c.Theme()
	inks := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, b := range tiles {
				ink := inks[i%4]
				cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Key(strconv.Quote(b.Title))
				cellHot := kit.Hover(cell)
				if b.Wide {
					cell.Style(s.ColumnSpan(2))
				}
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(ink, 0.05+0.05*unit(cellHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(grid, cell, i).Children(func() {
					if b.Media != nil {
						ui.Box().Style(s.Width(s.Fill), s.AspectRatio(3), s.Overflow(s.Clip)).Children(func() {
							kit.Arrive(ui.Image(b.Media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.06}, 0)
						})
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(4))).Children(func() {
						tile(b.Icon, ink, t.Space(9))
						ui.Text(b.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0))
						kit.Muted(b.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
					})
				})
			}
		})
	})
	return root
}
