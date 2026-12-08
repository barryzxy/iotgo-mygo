package home

import (
	"fmt"
	"strconv"
	"strings"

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
	for i, s := range sensors {
		if s.Kind < DoorSensor || s.Kind > WindowSensor {
			panic(fmt.Sprintf("home: Sensors sensor %q has an unknown kind", s.Name))
		}
		names[i] = s.Name
	}
	unique("Sensors", names)
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	// The slice is host data reassigned wholesale, so poll a fingerprint of it;
	// when it moves, the Dynamic below redraws the list from the current sensors.
	fingerprint := hostKey(func() string {
		var b strings.Builder
		b.WriteString(strconv.Itoa(len(sensors)))
		for _, s := range sensors {
			b.WriteString("|")
			b.WriteString(s.Name)
			b.WriteString(strconv.FormatBool(s.Open))
		}
		return b.String()
	})
	root.Children(func() {
		ui.Dynamic(func() {
			_ = fingerprint.Get()
			open := 0
			for _, s := range sensors {
				if s.Open {
					open++
				}
			}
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
			list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5), 0))
			list.Children(func() {
				if len(sensors) == 0 {
					kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.TextAlign(style.Center), style.Padding(t.Space(5), t.Space(3)))
					return
				}
				for i, s := range sensors {
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3))).Role(ui.RoleListItem).Key(strconv.Quote(s.Name))
					kit.Stagger(list, row, i).Children(func() {
						mark := "door-closed"
						switch {
						case s.Kind == DoorSensor && s.Open:
							mark = "door-open"
						case s.Kind == WindowSensor:
							mark = "app-window"
						}
						tile(mark, style.Palette.Warning, t.Space(9), func() bool { return s.Open })
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
							ui.Text(s.Name).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
								if s.Room != "" {
									kit.Muted(s.Room).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true), style.MaxWidth(t.Space(28)), style.SingleLine(true))
								}
								if s.Since != "" {
									kit.Muted(s.Since).Style(style.FontSize(t.Rem(0.7)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								}
							})
						})
						state, ink := o.Closed, style.Palette.Success
						if s.Open {
							state, ink = o.Open, style.Palette.Warning
						}
						kit.Arrive(kit.Chip(state, ink), style.Transform{Scale: 0.8}, 0).Key(state)
					})
				}
			})
		})
	})
	return root
}
