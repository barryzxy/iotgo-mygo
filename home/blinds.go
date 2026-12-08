package home

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlindsOptions word the blinds; Level takes the percent open.
type BlindsOptions struct{ Room, Open, Closed, Level, Position string }

// Blinds slides blinds open and shut; cue Tick.
func Blinds(name string, open *float64, o BlindsOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || open == nil || !(*open >= 0 && *open <= 1) {
		panic(fmt.Sprintf("home: Blinds %q needs an open share of 0 to 1", name))
	}
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Level, "%d%% open")
	def(&o.Position, "Position")
	t := ui.Untrack(c.Theme)
	openSig := ptr(open)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Align(s.Center)).Children(func() {
			win := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(22))).Style(s.NoShrink(true), s.Radius(t.Radius), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.Border))
			// One animated value per mount; the slider and host-side writes both move it.
			k := ui.AnimateTo(func() float32 { return float32(openSig.Get()) }, ui.Smooth)
			win.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, s.Palette.Accent.Alpha(0.12), t.Radius)
				p.Line(r.X+r.W/2, r.Y, r.X+r.W/2, r.Y+r.H, 1, s.Palette.Border)
				p.Line(r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, 1, s.Palette.Border)
				const slats = 10
				drop := r.H * (1 - k.Get())
				gap := drop / slats
				for i := 0; i < slats; i++ {
					y := r.Y + float32(i)*gap
					p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: max(gap*0.8, t.Space(0.5))}, t.SurfaceHover.Mix(t.Border, 0.6), 0)
				}
				p.Fill(ui.Rect{X: r.X, Y: r.Y + drop, W: r.W, H: t.Space(1)}, s.Palette.TextMuted, 0)
			}))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Room != "" {
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				// The readout follows the same signal, so dragging the slider updates it live.
				kit.Numeric(func() string {
					pct := int(math.Round(openSig.Get() * 100))
					switch pct {
					case 0:
						return o.Closed
					case 100:
						return o.Open
					}
					return fmt.Sprintf(o.Level, pct)
				}).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(1.5), 0, 0, 0)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		slider := ui.Slider(openSig, 0, 1).Step(0.05).Label(o.Position).Style(s.Width(s.Fill))
		slider.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Blinds", "moved", "percent", int(math.Round(openSig.Get()*100)))
		})
	})
	return root
}
