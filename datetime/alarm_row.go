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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		info := ui.Column().Style(s.Grow(1), s.Gap(t.Space(2)))
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		info.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(*on) }, ui.Smooth).Get())).Children(func() {
			ui.Column().Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(i18n.FormatDate(locale(), at, i18n.DateOptions{Skeleton: "jm"})).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(600))
				kit.Muted(label)
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			choice.DayToggles(label, days, o.Days).OnChange(func() {
				root.SetChanged()
				kit.Log("AlarmRow", "days")
			})
		})
		// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		kit.Change(ui.Switch(on).Label(label), sound.Toggle, func() {
			root.SetChanged()
			kit.Log("AlarmRow", "switched", "on", *on)
		})
	})
}
