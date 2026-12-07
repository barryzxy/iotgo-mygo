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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, b := range tiles {
				ink := inks[i%4]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(b.Title))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(2)), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				if b.Wide {
					// TODO(mygo 1.0): .ColumnSpan is an attribute now: put s.ColumnSpan(…) in the element's Style, given a signal or a function of the state
					cell.ColumnSpan(2)
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				cell.Background(cell.AnimateColor("bg", t.Background.Mix(ink, 0.05+0.05*unit(cell.Hovered())), ui.Snappy))
				kit.Stagger(grid, cell, i).Children(func() {
					if b.Media != nil {
						ui.Box().Style(s.Width(s.Fill), s.AspectRatio(3), s.Overflow(s.Clip)).Children(func() {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(ui.Image(b.Media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.06}, 0)
						})
					}
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(4))).Children(func() {
						tile(b.Icon, ink, t.Space(9))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(b.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(b.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
					})
				})
			}
		})
	})
	return root
}
