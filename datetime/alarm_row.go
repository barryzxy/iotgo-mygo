package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlarmRowOptions tune an AlarmRow.
type AlarmRowOptions struct {
	// Days names the day toggles.
	Days choice.DayTogglesOptions
}

// AlarmRow shows time, days and a switch; off dims it.
func AlarmRow(label string, at time.Time, days *[7]bool, on *bool, o AlarmRowOptions) ui.Element {
	c := ui.Current()
	if label == "" || days == nil || on == nil {
		panic("datetime: AlarmRow needs a label, days and a switch")
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	return root.Children(func() {
		info := ui.Column().Style(s.Grow(1), s.Gap(t.Space(2)))
		info.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(*on) }, ui.Smooth).Get())).Children(func() {
			ui.Column().Children(func() {
				ui.Text(i18n.FormatDate(locale(), at, i18n.DateOptions{Skeleton: "jm"})).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(label)
			})
			choice.DayToggles(label, days, o.Days).OnChange(func() {
				root.SetChanged()
				kit.Log("AlarmRow", "days")
			})
		})
		kit.Change(ui.Switch(on).Label(label), sound.Toggle, func() {
			root.SetChanged()
			kit.Log("AlarmRow", "switched", "on", *on)
		})
	})
}
