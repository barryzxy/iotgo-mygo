package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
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
	Color s.Color
	// Reverse turns the ring counter-clockwise.
	Reverse bool
}

// SpinningText lays characters around a circle and rotates them together.
func SpinningText(text string, o SpinningTextOptions) ui.Element {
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
	col := pickColor(o.Color, s.Palette.Text)

	runes := []rune(text)
	n := len(runes)
	cell := o.FontSize * 1.4
	diameter := o.Radius*2 + cell*2
	center := diameter / 2

	stage := ui.Box().Style(s.Width(diameter), s.Height(diameter))
	spin := ui.Loop(o.Duration, ui.Linear)
	return stage.Children(func() {
		// 转角是循环进度：写成绑定，环才一格一格转，而不是建件那刻定死。
		base := func() float32 {
			if prefersStill() || n == 0 {
				return 0
			}
			b := spin.Get() * 360
			if o.Reverse {
				return -b
			}
			return b
		}
		for i, r := range runes {
			if r == ' ' {
				continue
			}
			deg := func() float32 { return base() + (float32(i)/float32(max(n, 1)))*360 }
			place := func() ui.Point {
				rad := (deg() - 90) * float32(math.Pi) / 180
				return ui.Point{
					X: center + o.Radius*float32(math.Cos(float64(rad))) - cell/2,
					Y: center + o.Radius*float32(math.Sin(float64(rad))) - cell/2,
				}
			}
			ui.Box().Key(i).Style(s.Position(s.Absolute), s.Left(func() float32 { return place().X }), s.Top(func() float32 { return place().Y }), s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center), s.Rotate(deg)).Children(func() {
				ui.Text(string(r)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
			})
		}
	})
}
