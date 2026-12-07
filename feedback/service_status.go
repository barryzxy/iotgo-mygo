package feedback

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServiceState is operational, degraded or down.
type ServiceState uint8

// The three service states.
const (
	Operational ServiceState = iota
	Degraded
	Down
)

// Service is a name, state and uptime, 0 to 1.
type Service struct {
	Name   string
	State  ServiceState
	Uptime float64
}

// ServiceStatusOptions tune a ServiceStatus.
type ServiceStatusOptions struct {
	// States name the three states; English when zero.
	States [3]string
	// Uptime writes the uptime percent; "%.2f%%" when empty.
	Uptime string
}

// ServiceStatus is service rows with status dots and uptime.
func ServiceStatus(services []Service, o ServiceStatusOptions) ui.Element {
	c := ui.Current()
	names := make([]string, len(services))
	for i, s := range services {
		fraction("ServiceStatus", s.Uptime)
		if s.Name == "" || slices.Contains(names[:i], s.Name) || s.State > Down {
			panic("feedback: ServiceStatus needs distinct names and known states")
		}
		names[i] = s.Name
	}
	if len(services) == 0 {
		panic("feedback: ServiceStatus needs services")
	}
	if o.States == ([3]string{}) {
		o.States = [3]string{"Operational", "Degraded", "Down"}
	}
	if o.Uptime == "" {
		o.Uptime = "%.2f%%"
	}
	t := c.Theme()
	tints := [3]style.Color{style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	root := kit.Card().Style(style.Width(style.Fill), style.Gap(1)).Dividers(style.Rule{Width: 1, Color: style.Palette.Border})
	return root.Children(func() {
		for i, s := range services {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.Name)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Gap(t.Space(3)), style.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleStatus).Label(s.Name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, style.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				dot := ui.Box().Size(t.Space(2), t.Space(2)).Style(style.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				dot.Background(dot.AnimateColor("tint", tints[s.State], quick))
				ui.Text(s.Name).Style(style.Grow(1))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.States[s.State]).Style(style.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MinWidth(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Uptime, s.Uptime*100)).Style(style.FontSize(t.Rem(0.85)), style.MinWidth(t.Space(16)), style.TextAlign(style.End))
			})
		}
	})
}
