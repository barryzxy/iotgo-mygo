package datetime

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// zones are common IANA zones, the default choices.
var zones = []string{"UTC", "Pacific/Honolulu", "America/Anchorage", "America/Los_Angeles", "America/Denver",
	"America/Chicago", "America/New_York", "America/Sao_Paulo", "Europe/London", "Europe/Paris", "Europe/Berlin",
	"Europe/Moscow", "Africa/Cairo", "Africa/Johannesburg", "Asia/Dubai", "Asia/Kolkata", "Asia/Bangkok",
	"Asia/Shanghai", "Asia/Singapore", "Asia/Tokyo", "Australia/Sydney", "Pacific/Auckland"}

// ZoneSelectOptions tune a ZoneSelect.
type ZoneSelectOptions struct {
	// Zones are the choices; common IANA zones when nil.
	Zones []string
	// Search tunes the filter's copy.
	Search choice.SearchDropdownOptions
}

// ZoneSelect picks a time zone from a filtered list.
func ZoneSelect(label string, zone *string, o ZoneSelectOptions) ui.Element {
	c := ui.Current()
	if o.Zones == nil {
		o.Zones = zones
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	root := kit.Arrive(ui.Column().Style(s.AlignSelf(s.Start)), s.Transform{Y: c.Theme().Space(2)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		choice.SearchDropdown(label, o.Zones, zone, o.Search).OnChange(func() {
			root.SetChanged()
			kit.Log("ZoneSelect", "picked")
		})
	})
}
