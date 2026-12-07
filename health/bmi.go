package health

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BMIOptions word the scale; Bands run under to obese.
type BMIOptions struct {
	Title string
	Bands [4]string
}

// BMI places body mass index on a 15–40 band scale.
func BMI(kg, meters float64, o BMIOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "BMI")
	if !(kg >= 2 && kg <= 500) || !(meters >= 0.4 && meters <= 2.6) {
		panic(fmt.Sprintf("health: BMI %q needs 2 to 500 kg and 0.4 to 2.6 m, got %v and %v", o.Title, kg, meters))
	}
	for i, b := range [...]string{"Underweight", "Healthy", "Overweight", "Obese"} {
		def(&o.Bands[i], b)
	}
	t := c.Theme()
	bmi := kg / (meters * meters)
	cuts := [5]float64{15, 18.5, 25, 30, 40}
	band := 3
	for i := 1; i < 4; i++ {
		if bmi < cuts[i] {
			band = i - 1
			break
		}
	}
	inks := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	pos := float32((math.Max(15, math.Min(40, bmi)) - 15) / 25)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleMeter).Label(o.Title)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.1f", math.Floor(bmi*10)/10)).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(band)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(o.Bands[band], inks[band]), s.Transform{Scale: 0.7}, 0)
		})
		// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		scale := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(7)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		x := scale.AnimateTo("at", pos, ui.Bouncy)
		scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			bar := r.H * 0.4
			y := r.Y + r.H - bar
			for i := range 4 {
				a := float32((cuts[i] - 15) / 25)
				b := float32((cuts[i+1] - 15) / 25)
				p.Fill(ui.Rect{X: r.X + r.W*a + 1, Y: y, W: r.W*(b-a) - 2, H: bar}, inks[i].Alpha(0.75), bar/2)
			}
			mx := r.X + r.W*max(0, min(1, x))
			var tip ui.Path
			tip.MoveTo(mx-t.Space(1.5), r.Y).LineTo(mx+t.Space(1.5), r.Y).LineTo(mx, y-t.Space(0.5))
			p.FillPath(tip.Close(), s.Palette.Text)
		}))
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			for i := range 4 {
				share := float32((cuts[i+1] - cuts[i]) / 25)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Grow(share) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Bands[i]).Style(s.FontSize(t.Rem(0.6)), s.Grow(share), s.Basis(0), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
			}
		})
	})
	return root
}
