package home

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlugOptions word the plug; zero Today hides the day's use.
type PlugOptions struct {
	Room, Watts, Used, Switch string
	Today                     float64
}

// Plug switches an outlet, showing its draw; cue Toggle.
func Plug(name string, on *bool, watts float64, o PlugOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || on == nil || !(watts >= 0 && watts <= 1e5) || !(o.Today >= 0 && o.Today <= 1e6) {
		panic(fmt.Sprintf("home: Plug %q needs an on state, 0 to 1e5 watts and 0 to 1e6 kWh today", name))
	}
	def(&o.Watts, "%s W")
	def(&o.Used, "%s kWh today")
	def(&o.Switch, "Switch %s")
	t := c.Theme()
	draw := 0.0
	if *on {
		draw = watts
	}
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			mark := "plug"
			if *on {
				mark = "plug-zap"
			}
			tile(mark, s.Palette.Warning, t.Space(11), *on)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Warning, unit(*on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Watts, strconv.FormatFloat(draw, 'f', 1, 64))).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.TextMuted.Mix(t.Warning, unit(*on))), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					if o.Today > 0 {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Used, strconv.FormatFloat(o.Today, 'f', 2, 64))).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					}
				})
				if o.Room != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("switch")
			sw := toggle(fmt.Sprintf(o.Switch, name), *on)
			// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			sw.OnClick(func() {
				*on = !*on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Plug", "switched", "on", *on)
			})
		})
	})
	return root
}
