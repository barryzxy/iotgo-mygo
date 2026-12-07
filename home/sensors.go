package home

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SensorKind is what a contact sensor guards.
type SensorKind int

const (
	DoorSensor SensorKind = iota
	WindowSensor
)

// Sensor is one contact sensor; Since is shown as given.
type Sensor struct {
	Name, Room, Since string
	Kind              SensorKind
	Open              bool
}

// SensorsOptions word the list; Count takes the open count.
type SensorsOptions struct{ Title, Open, Closed, AllClosed, Count, Empty string }

// Sensors lists door and window sensors with their state.
func Sensors(sensors []Sensor, o SensorsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Sensors")
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.AllClosed, "All closed")
	def(&o.Count, "%d open")
	def(&o.Empty, "No sensors yet")
	names := make([]string, len(sensors))
	open := 0
	for i, s := range sensors {
		if s.Kind < DoorSensor || s.Kind > WindowSensor {
			panic(fmt.Sprintf("home: Sensors sensor %q has an unknown kind", s.Name))
		}
		names[i] = s.Name
		if s.Open {
			open++
		}
	}
	unique("Sensors", names)
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("shield-check", o.Title, func() {
			if len(sensors) == 0 {
				return
			}
			if open == 0 {
				kit.Chip(o.AllClosed, style.Palette.Success)
			} else {
				kit.Chip(fmt.Sprintf(o.Count, open), style.Palette.Warning)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5), 0))
		list.Children(func() {
			if len(sensors) == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.TextAlign(style.Center), style.Padding(t.Space(5), t.Space(3)))
				return
			}
			for i, s := range sensors {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(s.Name))
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3))).Role(ui.RoleListItem)
				kit.Stagger(list, row, i).Children(func() {
					mark := "door-closed"
					switch {
					case s.Kind == DoorSensor && s.Open:
						mark = "door-open"
					case s.Kind == WindowSensor:
						mark = "app-window"
					}
					tile(mark, style.Palette.Warning, t.Space(9), s.Open)
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
							if s.Room != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(s.Room).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true), style.MaxWidth(t.Space(28)), style.SingleLine(true))
							}
							if s.Since != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(s.Since).Style(style.FontSize(t.Rem(0.7)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
							}
						})
					})
					state, ink := o.Closed, style.Palette.Success
					if s.Open {
						state, ink = o.Open, style.Palette.Warning
					}
					c.Key(state)
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(kit.Chip(state, ink), style.Transform{Scale: 0.8}, 0)
				})
			}
		})
	})
	return root
}
