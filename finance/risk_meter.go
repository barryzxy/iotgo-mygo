package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RiskMeterOptions word the scale; Levels name each step.
type RiskMeterOptions struct {
	Title, Low, High, Of string
	Levels               [5]string
}

// RiskMeter marks risk one through five on a colored scale.
func RiskMeter(level int, o RiskMeterOptions) ui.Element {
	c := ui.Current()
	if level < 1 || level > 5 {
		panic(fmt.Sprintf("finance: RiskMeter level %d must be 1–5", level))
	}
	def(&o.Title, "Risk level")
	def(&o.Low, "Low risk")
	def(&o.High, "High risk")
	def(&o.Of, "%d of 5")
	for i, name := range [...]string{"Very low", "Low", "Moderate", "High", "Very high"} {
		def(&o.Levels[i], name)
	}
	t := c.Theme()
	inks := [...]s.Color{s.Palette.Success, t.Success.Mix(t.Warning, 0.5), s.Palette.Warning, t.Warning.Mix(t.Danger, 0.5), s.Palette.Danger}
	ink := inks[level-1]
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("shield", ink)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)))
				ui.Text(o.Levels[level-1]).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.Width(s.Fill), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			kit.Chip(fmt.Sprintf(o.Of, level), ink)
		})
		scale := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(6)))
		at := scale.AnimateTo("level", float32(level-1), ui.Bouncy)
		lit := make([]s.Color, 5)
		for i := range lit {
			lit[i] = scale.AnimateColor(fmt.Sprint("seg", i), t.SurfaceHover.Mix(inks[i], unit(i < level)), ui.Snappy)
		}
		marker := scale.AnimateColor("marker", ink, ui.Snappy)
		scale.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			gap := t.Space(1)
			w := (r.W - 4*gap) / 5
			y := r.Y + r.H - t.Space(2)
			for i, col := range lit {
				p.Fill(ui.Rect{X: r.X + float32(i)*(w+gap), Y: y, W: w, H: t.Space(2)}, col, 999)
			}
			cx := r.X + at*(w+gap) + w/2
			var pin ui.Path
			pin.MoveTo(cx-t.Space(1.25), r.Y).LineTo(cx+t.Space(1.25), r.Y).LineTo(cx, r.Y+t.Space(2)).Close()
			p.FillPath(&pin, marker)
		}))
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			kit.Muted(o.Low).Style(s.FontSize(t.Rem(0.75)), s.Grow(1))
			kit.Muted(o.High).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
		})
	})
	return root
}
