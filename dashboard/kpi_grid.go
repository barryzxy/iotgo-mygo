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
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, tile := range tiles {
			box := kit.Card().Style(s.Gap(t.Space(1.5)), s.Padding(theme.InsetCard.Pad()), s.MinWidth(0)).Key(tile.Label)
			boxHot := kit.
				Hover(box)

			box.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, 0.5*unit(boxHot.Get())) }, ui.Snappy).Get))
			kit.Stagger(root, box, i).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					if tile.Icon != "" {
						ui.Icon(icon.Must(tile.Icon)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true))
					}
					kit.Muted(tile.Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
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
					series(fmt.Sprintf("KPIGrid tile %q", tile.Label), points, s.Palette.Accent).Style(s.Height(t.Space(10)))
				}
			})
		}
	})
	return root
}
