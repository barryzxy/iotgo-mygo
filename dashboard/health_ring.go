package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HealthRingOptions word the card; Note sits under the band.
type HealthRingOptions struct{ Label, Good, Fair, Poor, Note string }

// HealthRing shows health as a filling ring and a band.
func HealthRing(score int, o HealthRingOptions) ui.Element {
	c := ui.Current()
	if score < 0 || score > 100 {
		panic(fmt.Sprintf("dashboard: HealthRing score %d must be 0–100", score))
	}
	def(&o.Label, "Health")
	def(&o.Good, "Healthy")
	def(&o.Fair, "Needs attention")
	def(&o.Poor, "Critical")
	t := c.Theme()
	band, ink := o.Poor, s.Palette.Danger
	switch {
	case score >= 80:
		band, ink = o.Good, s.Palette.Success
	case score >= 50:
		band, ink = o.Fair, s.Palette.Warning
	}
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(theme.InsetCard.Pad()))
	root.Children(func() {
		ring := ui.Box().Style(s.Width(t.Space(28)), s.Height(t.Space(28))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		fill := ui.AnimateTo(func() float32 { return float32(score) / 100 }, ui.Smooth).Get()
		tint := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get()
		ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(2))
			p.StrokePath(&path, t.Space(3), s.Palette.SurfaceHover)
			if fill > 0 {
				p.StrokePath(path.Trim(0, fill), t.Space(3), tint)
			}
		}))
		ring.Children(func() {
			kit.Numeric(fmt.Sprint(score)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
			kit.Chip(band, ink).Style(s.AlignSelf(s.Start))
			if o.Note != "" {
				ui.Text(o.Note).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
			}
		})
	})
	return root
}
