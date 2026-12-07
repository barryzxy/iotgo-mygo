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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(columns, s.Fr(1))), s.Gap(t.Space(3))).Children(func() {
		for i, tile := range tiles {
			cols, rows := max(tile.Cols, 1), max(tile.Rows, 1)
			if tile.Cols < 0 || tile.Rows < 0 || cols > columns {
				panic("layout: Bento tile span out of range")
			}
			// TODO(mygo 1.0): Card no longer takes a context: give the key to the element it makes with .Key
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .ColumnSpan(cols) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.ColumnSpan(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .RowSpan(rows) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.RowSpan(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Lift(kit.Card().Key(i).Style(s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)))).Style(s.ColumnSpan(int16(cols)), s.RowSpan(int16(rows))).
				Children(tile.Content)
		}
	})
}
