package home

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightOptions word the light; Tones are warm, daylight and cool.
type LightOptions struct {
	Room, Off, Level, Brightness, Switch string
	Tones                                [3]string
}

// Light switches a lamp, dims and tints it; cue Toggle.
func Light(name string, on *bool, level *float64, tone *int, o LightOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || on == nil || level == nil || tone == nil {
		panic(fmt.Sprintf("home: Light %q needs a name, an on state, a level and a tone", name))
	}
	if !(*level >= 0.01 && *level <= 1) || *tone < 0 || *tone > 2 {
		panic(fmt.Sprintf("home: Light %q needs a level of 0.01 to 1 and a tone of 0 to 2", name))
	}
	def(&o.Off, "Off")
	def(&o.Level, "%d%%")
	def(&o.Brightness, "Brightness")
	def(&o.Switch, "Switch %s")
	for i, s := range [...]string{"Warm", "Daylight", "Cool"} {
		def(&o.Tones[i], s)
	}
	t := c.Theme()
	inks := [3]style.Color{style.Palette.Warning, t.Warning.Mix(t.Background, 0.55), style.Palette.Accent}
	ink := inks[*tone]
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			mark := "lightbulb-off"
			if *on {
				mark = "lightbulb"
			}
			tile(mark, ink, t.Space(11), *on)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				if o.Room != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				}
			})
			state := o.Off
			if *on {
				state = fmt.Sprintf(o.Level, int(math.Round(*level*100)))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("state")
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Text, unit(*on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(state).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true), style.TextColor(t.TextMuted.Mix(t.Text, unit(*on)))).
				ContentTransition(ui.ContentTransition{Numeric: true})
			c.Key("switch")
			sw := toggle(fmt.Sprintf(o.Switch, name), *on)
			// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			sw.OnClick(func() {
				*on = !*on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Light", "switched", "on", *on)
			})
		})
		slider := ui.Slider(level, 0.01, 1).Step(0.01).Label(o.Brightness).Style(style.Width(style.Fill)).Disabled(!*on)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if slider.Changed() {
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("Light", "dimmed", "percent", int(math.Round(*level*100)))
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			for i, name := range o.Tones {
				picked := i == *tone
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Checked(picked).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(999)).Disabled(!*on))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Border(1, b.AnimateColor("edge", t.Border.Mix(t.Accent, unit(picked)), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, 0.08*unit(picked)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Background(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(style.NoShrink(true), style.Radius(999), style.Background(inks[i]))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(name).Style(style.FontSize(t.Rem(0.74)), style.MinWidth(0), style.SingleLine(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !picked {
					*tone = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Light", "tone", "index", i)
				}
			}
		})
	})
	return root
}
