package home

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceOptions word the tile; Switch takes the name.
type DeviceOptions struct{ Room, On, Off, Switch string }

// Device is a tile that switches one device; cue Toggle.
func Device(name, mark string, on *bool, o DeviceOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || mark == "" || on == nil {
		panic(fmt.Sprintf("home: Device %q needs a name, an icon and an on state", name))
	}
	def(&o.On, "On")
	def(&o.Off, "Off")
	def(&o.Switch, "Switch %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Switch, name)).Checked(*on).Style(s.Direction(s.Vertical), s.MinWidth(0), s.Gap(t.Space(3)), s.Padding(t.Space(3.5)), s.Radius(t.Radius*1.5), s.Align(s.Stretch)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0)
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Border(1, b.AnimateColor("edge", t.Border.Mix(t.Accent, 0.5*unit(*on)), ui.Snappy))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, 0.6*unit(b.Hovered())).Mix(t.Accent, 0.07*unit(*on)), ui.Snappy))
	b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
			tile(mark, s.Palette.Accent, t.Space(10), *on)
			ui.Spacer()
			track := ui.Box().Size(t.Space(8), t.Space(4.5)).Style(s.NoShrink(true), s.Radius(999))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			track.Background(track.AnimateColor("track", t.SurfaceHover.Mix(t.Accent, unit(*on)), ui.Snappy))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			x := track.AnimateTo("knob", unit(*on), ui.Snappy)
			pad := t.Space(0.5)
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				d := r.H - 2*pad
				p.Fill(ui.Rect{X: r.X + pad + x*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, s.Palette.Background, d/2)
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				state := o.Off
				if *on {
					state = o.On
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(state)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, unit(*on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Text(state).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(t.TextMuted.Mix(t.Accent, unit(*on))), s.NoShrink(true)),
					s.Transform{Y: t.Space(1)}, 0)
				if o.Room != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
	// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		*on = !*on
		b.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Device", "switched", "on", *on)
	})
	return b
}
