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
	t := c.Theme()
	pct := int(math.Round(*open * 100))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3.5)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Border(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			win := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(22))).Style(s.NoShrink(true), s.Radius(t.Radius), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.Border))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := win.AnimateTo("open", float32(*open), ui.Smooth)
			win.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, s.Palette.Accent.Alpha(0.12), t.Radius)
				p.Line(r.X+r.W/2, r.Y, r.X+r.W/2, r.Y+r.H, 1, s.Palette.Border)
				p.Line(r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2, 1, s.Palette.Border)
				const slats = 10
				drop := r.H * (1 - k)
				gap := drop / slats
				for i := 0; i < slats; i++ {
					y := r.Y + float32(i)*gap
					p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: max(gap*0.8, t.Space(0.5))}, t.SurfaceHover.Mix(t.Border, 0.6), 0)
				}
				p.Fill(ui.Rect{X: r.X, Y: r.Y + drop, W: r.W, H: t.Space(1)}, s.Palette.TextMuted, 0)
			}))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Room != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				state := fmt.Sprintf(o.Level, pct)
				switch pct {
				case 0:
					state = o.Closed
				case 100:
					state = o.Open
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(state).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(1.5), 0, 0, 0)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		slider := ui.Slider(open, 0, 1).Step(0.05).Label(o.Position).Style(s.Width(s.Fill))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		slider.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Blinds", "moved", "percent", int(math.Round(*open*100)))
		})
	})
	return root
}
