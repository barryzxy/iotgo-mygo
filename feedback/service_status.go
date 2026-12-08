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
	t := ui.Untrack(c.Theme)
	tints := [3]style.Color{style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	root := kit.Card().Style(style.Width(style.Fill), style.Gap(1)).Dividers(style.Rule{Width: 1, Color: style.Palette.Border})
	return root.Children(func() {
		for i, s := range services {
			row := ui.Row().Style(style.Gap(t.Space(3)), style.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleStatus).Label(s.Name).Key(s.Name)
			kit.Arrive(row, style.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				dot := ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2))).Style(style.Radius(999))
				dot.Style(style.Background(ui.AnimateColorTo(func() style.Color { return tints[s.State] }, quick).Get))
				ui.Text(s.Name).Style(style.Grow(1))
				kit.Muted(o.States[s.State]).Style(style.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
				kit.Numeric(fmt.Sprintf(o.Uptime, s.Uptime*100)).Style(style.FontSize(t.Rem(0.85)), style.MinWidth(t.Space(16)), style.TextAlign(style.End))
			})
		}
	})
}
