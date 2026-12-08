package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile is a label and Lucide icon.
type Tile struct{ Label, Icon string }

// GridViewOptions tune a GridView.
type GridViewOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// GridView is a ui.GridView of chosen tiles.
func GridView(label string, tiles []Tile, chosen *int, o GridViewOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(tiles) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(tiles) {
		panic(fmt.Sprintf("data: GridView %q needs tiles and a choice or -1", label))
	}
	for _, tl := range tiles {
		if tl.Label == "" {
			panic(fmt.Sprintf("data: GridView %q tiles need labels", label))
		}
		icon.Must(tl.Icon)
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	grid := ui.NewSignal(ui.GridState{})
	grid.Selected = chosen
	grid.Label = func(i int) string { return tiles[i].Label }
	root.Children(func() {
		g := ui.GridView(grid, len(tiles), t.Space(28), t.Space(24), func(i int) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5))).Children(func() {
				badge := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
				k := 1 + 0.12*ui.AnimateTo(func() float32 { return unit(i == *chosen) }, ui.Bouncy).Get()
				badge.Style(s.ScaleX(k), s.ScaleY(k)).Children(func() {
					ui.Icon(icon.Must(tiles[i].Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Text(tiles[i].Label).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
			})
		}).Label(label).Style(s.Gap(t.Space(1)), s.Grow(1))
		g.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("GridView", "chose", "index", *chosen)
		})
	})
	return root
}
