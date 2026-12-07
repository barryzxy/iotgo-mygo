package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VacuumState is where a robot vacuum is in its run.
type VacuumState int

const (
	Docked VacuumState = iota
	Cleaning
	Returning
)

// VacuumOptions word the vacuum; States run docked to returning.
type VacuumOptions struct {
	Room, Start, Dock, Battery string
	States                     [3]string
}

// Vacuum starts and docks a robot vacuum; cue Tap.
func Vacuum(name string, state *VacuumState, battery float64, o VacuumOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || state == nil || *state < Docked || *state > Returning || !(battery >= 0 && battery <= 1) {
		panic(fmt.Sprintf("home: Vacuum %q needs a known state and a battery of 0 to 1", name))
	}
	def(&o.Start, "Start")
	def(&o.Dock, "Dock")
	def(&o.Battery, "%d%%")
	for i, s := range [...]string{"Docked", "Cleaning", "Returning"} {
		def(&o.States[i], s)
	}
	t := c.Theme()
	inks := [3]style.Color{style.Palette.TextMuted, style.Palette.Accent, style.Palette.Warning}
	charge := style.Palette.Success
	switch {
	case battery < 0.2:
		charge = style.Palette.Danger
	case battery < 0.5:
		charge = style.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			tile("bot", inks[*state], t.Space(10), *state != Docked)
			// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(*state)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(inks[*state]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(ui.Text(o.States[*state]).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.TextColor(inks[*state]), style.NoShrink(true)), style.Transform{Y: t.Space(1)}, 0)
					if o.Room != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					}
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(charge)).Children(func() {
				glyph("battery-charging", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Battery, int(math.Round(battery*100)))).Style(style.FontSize(t.Rem(0.76)), style.FontWeight(style.Bold), style.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		floor := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(24)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
		var sweep float32
		if *state == Cleaning {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			sweep = floor.Loop("sweep", 9*time.Second, ui.Linear)
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		home := floor.AnimateTo("home", unit(*state != Cleaning), ui.Animation{Duration: 1200 * time.Millisecond, Ease: ui.EaseInOut})
		floor.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			pad, rr := t.Space(3), t.Space(2.5)
			dock := ui.Rect{X: r.X + pad, Y: r.Y + r.H - pad - rr, W: rr * 2, H: rr}
			p.Fill(dock, style.Palette.Border, t.Space(0.5))
			// A lawnmower path: four passes across and back.
			lane := float64(sweep) * 4
			pass := math.Floor(lane)
			f := float32(lane - pass)
			if int(pass)%2 == 1 {
				f = 1 - f
			}
			x0, x1 := r.X+pad+rr, r.X+r.W-pad-rr
			y := r.Y + pad + rr + (r.H-2*pad-2*rr)*float32(pass)/3
			bx, by := x0+(x1-x0)*f, y
			dx, dy := dock.X+rr, dock.Y-rr*0.2
			x, yy := bx+(dx-bx)*home, by+(dy-by)*home
			p.FillPath(ring(x, yy, rr), style.Palette.Background)
			p.StrokePath(ring(x, yy, rr), t.Space(0.5), inks[*state])
			p.FillPath(ring(x, yy-rr*0.45, rr*0.22), inks[*state])
		}))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			act := func(label, mark string, ok bool, next VacuumState) {
				c.Key(label)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(label).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(2), t.Space(3)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border)).Disabled(!ok))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						glyph(mark, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(label).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && ok {
					*state = next
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Vacuum", "state", "to", int(next))
				}
			}
			act(o.Start, "play", *state != Cleaning, Cleaning)
			act(o.Dock, "house", *state == Cleaning, Returning)
		})
	})
	return root
}
