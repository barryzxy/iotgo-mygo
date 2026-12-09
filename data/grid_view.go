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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// The choice is the grid's own signal, mirrored into the app's field: a
	// key no tile has, -1, chooses none.
	sel := host(chosen)
	// sel 装配那一趟就带着宿主的当前格号，ui.Watch 的 prev 是零值，于是每轮重装配都
	// 把「本来选着第 3 格」听成刚选了一次；比上一趟才只认真正换了格。
	kit.WhenMoved(sel.Get, func(v, _ int) {
		if v >= 0 {
			sound.Play(sound.Select)
			kit.Log("GridView", "chose", "index", v)
		}
	})
	root.Children(func() {
		g := ui.GridView(index(len(tiles)), func(i int) int { return i }, func(i int, _ ui.ListRow) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5))).Children(func() {
				badge := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
				// The badge swells as its tile is chosen: the size is an
				// animated value the paint follows, since the tile is made once.
				badge.Style(ui.LivePose(ui.AnimatedPose{Scale: ui.AnimateTo(func() float32 { return 1 + 0.12*unit(sel.Get() == i) }, ui.Bouncy)})).Children(func() {
					ui.Icon(icon.Must(tiles[i].Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Text(tiles[i].Label).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
			})
		}).Label(label).Style(s.Gap(t.Space(1)), s.Grow(1)).ItemLabel(func(i int) string { return tiles[i].Label })
		g.CellSize(t.Space(28), t.Space(24)).Select(sel)
	})
	return root
}
