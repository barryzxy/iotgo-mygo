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
	// TODO(mygo 1.0): .Height(height(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	grid := ui.Local(root, "grid", func() ui.GridState { return ui.GridState{} })
	grid.Selected = chosen
	grid.Label = func(i int) string { return tiles[i].Label }
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		g := ui.GridView(grid, len(tiles), t.Space(28), t.Space(24), func(i int) {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				badge := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := 1 + 0.12*badge.AnimateTo("pop", unit(i == *chosen), ui.Bouncy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				badge.Style(s.ScaleX(k), s.ScaleY(k)).Children(func() {
					ui.Icon(icon.Must(tiles[i].Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tiles[i].Label).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
			})
		}).Label(label).Style(s.Gap(t.Space(1)), s.Grow(1))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		g.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("GridView", "chose", "index", *chosen)
		})
	})
	return root
}
