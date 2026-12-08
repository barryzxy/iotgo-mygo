package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BentoTile spans Cols and Rows; zero spans one.
type BentoTile struct {
	Cols, Rows int
	Content    func()
}

// Bento is a grid of spanning tiles; tiles lift.
func Bento(columns int, tiles []BentoTile) ui.Element {
	c := ui.Current()
	if columns < 1 {
		panic("layout: Bento needs a column")
	}
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(columns, s.Fr(1))), s.Gap(t.Space(3))).Children(func() {
		for i, tile := range tiles {
			cols, rows := max(tile.Cols, 1), max(tile.Rows, 1)
			if tile.Cols < 0 || tile.Rows < 0 || cols > columns {
				panic("layout: Bento tile span out of range")
			}
			kit.Lift(kit.Card().Key(i).Style(s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)))).Style(s.ColumnSpan(int16(cols)), s.RowSpan(int16(rows))).
				Children(tile.Content)
		}
	})
}
