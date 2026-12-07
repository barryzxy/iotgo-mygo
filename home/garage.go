package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GarageOptions word the door; OpenDoor and CloseDoor take the name.
type GarageOptions struct{ Open, Closed, Opening, Closing, OpenDoor, CloseDoor string }

// Garage opens and closes a garage door; cue Toggle.
func Garage(name string, open *bool, o GarageOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || open == nil {
		panic(fmt.Sprintf("home: Garage %q needs an open state", name))
	}
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Opening, "Opening…")
	def(&o.Closing, "Closing…")
	def(&o.OpenDoor, "Open %s")
	def(&o.CloseDoor, "Close %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		door := ui.Box().Size(t.Space(40), t.Space(28)).Style(s.NoShrink(true))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		k := door.AnimateTo("open", unit(*open), ui.Animation{Duration: 1800 * time.Millisecond, Ease: ui.EaseInOut})
		moving := k > 0.01 && k < 0.99 && (k < unit(*open)-0.005 || k > unit(*open)+0.005)
		state, ink := o.Closed, s.Palette.Success
		switch {
		case moving && *open:
			state, ink = o.Opening, s.Palette.Warning
		case moving:
			state, ink = o.Closing, s.Palette.Warning
		case *open:
			state, ink = o.Open, s.Palette.Warning
		}
		door.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			roof := t.Space(5)
			var house ui.Path
			house.MoveTo(r.X, r.Y+roof).LineTo(r.X+r.W/2, r.Y).LineTo(r.X+r.W, r.Y+roof).LineTo(r.X+r.W, r.Y+r.H).
				LineTo(r.X, r.Y+r.H).Close()
			p.FillPath(&house, s.Palette.SurfaceHover)
			bay := ui.Rect{X: r.X + r.W*0.15, Y: r.Y + roof + t.Space(3), W: r.W * 0.7, H: r.H - roof - t.Space(3)}
			p.Fill(bay, s.Palette.Text.Alpha(0.75), 0)
			drop := bay.H * (1 - k)
			const panels = 4
			for i := 0; i < panels; i++ {
				ph := drop / panels
				y := bay.Y + float32(i)*ph
				p.Fill(ui.Rect{X: bay.X, Y: y, W: bay.W, H: max(0, ph-t.Space(0.5))}, t.Background.Mix(t.Border, 0.5), 0)
			}
		}))
		// Own scope: caller words never meet the button key.
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(state)
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(state).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true)), s.Transform{Y: t.Space(1)}, 0)
		})
		label, mark := o.OpenDoor, "chevron-up"
		if *open {
			label, mark = o.CloseDoor, "chevron-down"
		}
		c.Key("door")
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(label, name)).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.Text, 0.12*unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph(mark, 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(label, name).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Garage", "door", "open", *open)
		})
	})
	return root
}
