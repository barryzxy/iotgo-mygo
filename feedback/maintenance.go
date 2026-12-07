package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MaintenanceOptions tune a Maintenance; empty copy reads English.
type MaintenanceOptions struct {
	Title, Text string
}

// Maintenance is a rocking tools icon and a message.
func Maintenance(o MaintenanceOptions) ui.Element {
	if o.Title == "" {
		o.Title = "Down for maintenance"
	}
	if o.Text == "" {
		o.Text = "We will be back shortly."
	}
	root, _ := state(icon.Must("wrench"), s.Palette.Warning, o.Title, o.Text, "", false, func(i ui.Element) {
		rock := ui.Loop(1400*time.Millisecond, ui.Bounce(ui.EaseInOut))
		i.Style(s.Rotate(func() float32 { return -14 + 28*rock.Get() }))
	})
	return root
}
