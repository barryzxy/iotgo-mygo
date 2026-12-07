package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TemperatureOptions name the slider, its ends and its middle.
type TemperatureOptions struct {
	Label, Precise, Balanced, Creative string
}

// Temperature is a slider from Precise to Creative.
func Temperature(value *float64, o TemperatureOptions) ui.Element {
	c := ui.Current()
	if value == nil || !(*value >= 0 && *value <= 1) {
		panic("agent: Temperature needs a value from 0 to 1")
	}
	def(&o.Label, "Temperature")
	def(&o.Precise, "Precise")
	def(&o.Balanced, "Balanced")
	def(&o.Creative, "Creative")
	t := c.Theme()
	mood := o.Balanced
	switch {
	case *value < 0.34:
		mood = o.Precise
	case *value > 0.66:
		mood = o.Creative
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			ui.Text(o.Label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
			kit.Muted(mood).FontSize(t.Rem(0.8)).ContentTransition(ui.ContentTransition{})
			kit.Numeric(fmt.Sprintf("%.2f", *value)).Bold().TextColor(style.Palette.Accent).Padding(t.Space(0.5), t.Space(2)).
				Radius(t.Radius).Background(style.Palette.Accent.Alpha(0.12))
		})
		s := ui.Slider(value, 0, 1).Label(o.Label).Style(style.Width(style.Fill))
		released(s, "Temperature", *value)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if s.Changed() {
			root.SetChanged()
		}
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			kit.Muted(o.Precise).FontSize(t.Rem(0.75)).Grow(1)
			kit.Muted(o.Creative).FontSize(t.Rem(0.75))
		})
	})
}
