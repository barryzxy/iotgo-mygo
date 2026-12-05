package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// SpinningTextOptions tunes the circular word.
type SpinningTextOptions struct {
	// Duration is one full revolution of the ring.
	Duration time.Duration
	// Radius is the circle the glyphs sit on, in DIPs.
	Radius float32
	// FontSize is each glyph's size; zero uses twelve.
	FontSize float32
	// FontWeight is each glyph's weight; zero uses five hundred.
	FontWeight int
	// Color is the glyph ink; zero takes the theme text.
	Color ui.Color
	// Reverse turns the ring counter-clockwise.
	Reverse bool
}

// SpinningText lays characters around a circle and rotates them together.
//
// Space glyphs are skipped so words keep their gaps along the ring; a
// reduce-motion host freezes the ring at its starting angle instead of spinning.
func SpinningText(c *ui.Context, text string, o SpinningTextOptions) ui.Element {
	t := c.Theme()
	if o.Duration <= 0 {
		o.Duration = 10 * time.Second
	}
	if o.Radius <= 0 {
		o.Radius = 46
	}
	if o.FontSize <= 0 {
		o.FontSize = 12
	}
	if o.FontWeight <= 0 {
		o.FontWeight = 500
	}
	col := pickColor(o.Color, t.Text)

	runes := []rune(text)
	n := len(runes)
	cell := o.FontSize * 1.4
	diameter := o.Radius*2 + cell*2
	center := diameter / 2

	stage := ui.Box(c).Width(diameter).Height(diameter)
	base := float32(0)
	if !still(c) && n > 0 {
		base = stage.Loop("crychic.spinningtext", o.Duration, ui.Linear) * 360
		if o.Reverse {
			base = -base
		}
	}
	stage.Children(func() {
		for i, r := range runes {
			if r == ' ' {
				continue
			}
			deg := base + (float32(i)/float32(max(n, 1)))*360
			rad := (deg - 90) * float32(math.Pi) / 180
			x := center + o.Radius*float32(math.Cos(float64(rad))) - cell/2
			y := center + o.Radius*float32(math.Sin(float64(rad))) - cell/2
			ui.Box(c).Key(i).Absolute().Left(x).Top(y).Width(cell).Height(cell).
				Center().Rotate(deg).Children(func() {
				ui.Text(c, string(r)).FontSize(o.FontSize).FontWeight(o.FontWeight).
					TextColor(col).SingleLine()
			})
		}
	})
	return stage
}
