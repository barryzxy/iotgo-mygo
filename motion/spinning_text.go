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
//
// Space glyphs are skipped so words keep their gaps along the ring; a
// reduce-motion host freezes the ring at its starting angle instead of spinning.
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

	// TODO(mygo 1.0): .Width(diameter) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(diameter) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	stage := ui.Box().Style(s.Width(diameter), s.Height(diameter))
	base := float32(0)
	if !still() && n > 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		base = stage.Loop("crychic.spinningtext", o.Duration, ui.Linear) * 360
		if o.Reverse {
			base = -base
		}
	}
	stage.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, r := range runes {
			if r == ' ' {
				continue
			}
			deg := base + (float32(i)/float32(max(n, 1)))*360
			rad := (deg - 90) * float32(math.Pi) / 180
			x := center + o.Radius*float32(math.Cos(float64(rad))) - cell/2
			y := center + o.Radius*float32(math.Sin(float64(rad))) - cell/2
			// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Box().Key(i).Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center)).Style(s.Rotate(deg)).Children(func() {
				// TODO(mygo 1.0): .FontSize(o.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .FontWeight(o.FontWeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontWeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(string(r)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
			})
		}
	})
	return stage
}
