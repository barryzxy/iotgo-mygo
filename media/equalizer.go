package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EqualizerOptions tune an Equalizer.
type EqualizerOptions struct {
	// Range bounds gains in dB; 12 by default.
	Range float64
	// Step snaps a gain; zero gives 1.
	Step float64
	// Height of a slider; zero gives the default.
	Height float32
}

// Equalizer edits band gains; the curve follows.
func Equalizer(label string, bands []string, gains []float64, o EqualizerOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(bands) == 0 || len(gains) != len(bands) {
		panic(fmt.Sprintf("media: Equalizer %q needs a label and one gain per band", label))
	}
	if o.Range == 0 {
		o.Range = 12
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if !(o.Range > 0) || math.IsInf(o.Range, 0) || !(o.Step > 0) || math.IsInf(o.Step, 0) {
		panic(fmt.Sprintf("media: Equalizer %q range and step must be finite and above 0", label))
	}
	for _, b := range bands {
		if b == "" {
			panic(fmt.Sprintf("media: Equalizer %q bands need names", label))
		}
	}
	t := c.Theme()
	size("Equalizer", label, &o.Height, t.Space(32))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		curve := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(16)), style.Radius(t.Radius), style.Background(style.Palette.Surface))
		gs := make([]float32, len(gains))
		for i, g := range gains {
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			gs[i] = curve.AnimateTo(fmt.Sprint("gain.", i), float32(g/o.Range), ui.Snappy)
		}
		curve.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			mid := r.Y + r.H/2
			p.Fill(ui.Rect{X: r.X, Y: mid, W: r.W, H: 1}, style.Palette.Border, 0)
			at := func(i int) int { return max(0, min(len(gs)-1, i)) }
			x := func(i int) float32 { return r.X + r.W*(float32(at(i))+0.5)/float32(len(gs)) }
			y := func(i int) float32 { return mid - gs[at(i)]*r.H*0.42 }
			var line, area ui.Path
			line.MoveTo(r.X, y(0)).LineTo(x(0), y(0))
			area.MoveTo(r.X, mid).LineTo(r.X, y(0)).LineTo(x(0), y(0))
			for i := 0; i+1 < len(gs); i++ {
				c1x, c1y := x(i)+(x(i+1)-x(i-1))/6, y(i)+(y(i+1)-y(i-1))/6
				c2x, c2y := x(i+1)-(x(i+2)-x(i))/6, y(i+1)-(y(i+2)-y(i))/6
				line.CubeTo(c1x, c1y, c2x, c2y, x(i+1), y(i+1))
				area.CubeTo(c1x, c1y, c2x, c2y, x(i+1), y(i+1))
			}
			end := len(gs) - 1
			line.LineTo(r.X+r.W, y(end))
			area.LineTo(r.X+r.W, y(end)).LineTo(r.X+r.W, mid).Close()
			p.FillPath(&area, style.Palette.Accent.Alpha(0.15))
			p.StrokePath(&line, t.Space(0.5), style.Palette.Accent)
			d := t.Space(1.5)
			for i := range gs {
				p.Fill(ui.Rect{X: x(i) - d/2, Y: y(i) - d/2, W: d, H: d}, style.Palette.Accent, d/2)
			}
		}))
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			for i := range bands {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Grow(1), style.Basis(0), style.Align(style.Center), style.Gap(t.Space(1))).Children(func() {
					s := choice.VerticalSlider(bands[i], &gains[i], -o.Range, o.Range,
						choice.VerticalSliderOptions{Height: o.Height, Step: o.Step})
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if s.Changed() {
						root.SetChanged()
						kit.Log("Equalizer", "changed", "band", i)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(bands[i]).Style(style.FontSize(t.Rem(0.75)), style.SingleLine(true))
				})
			}
		})
	})
}
