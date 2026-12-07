package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KPI is one tile; Icon is Lucide, Points a trend.
type KPI struct {
	Label, Value, Delta, Icon string
	Points                    []float64
}

// KPIGrid shows KPI tiles in two columns; values roll.
func KPIGrid(tiles []KPI) ui.Element {
	c := ui.Current()
	if len(tiles) == 0 {
		panic("dashboard: KPIGrid needs tiles")
	}
	names := make([]string, len(tiles))
	for i, tile := range tiles {
		if tile.Value == "" || len(tile.Points) == 1 {
			panic(fmt.Sprintf("dashboard: KPIGrid tile %q needs a value and no single point", tile.Label))
		}
		names[i] = tile.Label
	}
	unique("KPIGrid", names)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, tile := range tiles {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(tile.Label)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			box := kit.Card().Style(s.Gap(t.Space(1.5)), s.Padding(theme.InsetCard.Pad()), s.MinWidth(0))
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			box.BorderColor(box.AnimateColor("edge", t.Border.Mix(t.Accent, 0.5*unit(box.Hovered())), ui.Snappy))
			kit.Stagger(root, box, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					if tile.Icon != "" {
						ui.Icon(icon.Must(tile.Icon)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true))
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(tile.Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(tile.Value).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.5)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					if tile.Delta != "" {
						deltaChip(tile.Delta)
					}
				})
				if len(tile.Points) > 1 {
					points := make([]Point, len(tile.Points))
					for j, value := range tile.Points {
						points[j] = Point{Value: value}
					}
					// TODO(mygo 1.0): .Height(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					series(fmt.Sprintf("KPIGrid tile %q", tile.Label), points, s.Palette.Accent).Style(s.Height(t.Space(10)))
				}
			})
		}
	})
	return root
}
