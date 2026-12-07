package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegionValue is one region and value; Code tags it.
type RegionValue struct {
	Name, Code string
	Value      float64
}

// RegionsOptions word the card; Total takes the sum.
type RegionsOptions struct{ Title, Total string }

// Regions ranks regions with value bars and shares.
func Regions(regions []RegionValue, o RegionsOptions) ui.Element {
	c := ui.Current()
	if len(regions) == 0 {
		panic("dashboard: Regions needs regions")
	}
	names, peak, total := make([]string, len(regions)), 0.0, 0.0
	for i, region := range regions {
		if region.Value < 0 || !finite(region.Value) {
			panic(fmt.Sprintf("dashboard: Regions %q needs a finite value of zero or more", region.Name))
		}
		names[i] = region.Name
		peak = max(peak, region.Value)
		total += region.Value
	}
	unique("Regions", names)
	if !finite(total) {
		panic("dashboard: Regions total overflows")
	}
	def(&o.Title, "Regions")
	def(&o.Total, "%s total")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("map-pin", o.Title, func() { kit.Chip(fmt.Sprintf(o.Total, number(total)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, region := range regions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(region.Name)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(list, line, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						if region.Code != "" {
							// TODO(mygo 1.0): .Padding(theme.InsetBadge.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.NoShrink(true), s.Padding(theme.InsetBadge.Pad()), s.Radius(t.Space(1)), s.Background(s.Palette.Surface)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(region.Code).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
							})
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(region.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(number(region.Value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						share := 0.0
						if total > 0 {
							share = region.Value / total
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf("%.0f%%", 100*share)).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(9)), s.TextAlign(s.End), s.NoShrink(true))
					})
					fill := 0.0
					if peak > 0 {
						fill = region.Value / peak
					}
					progress(fill, s.Palette.Accent)
				})
			}
		})
	})
	return root
}
