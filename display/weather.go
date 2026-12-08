package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeatherCondition is the condition a Weather shows.
type WeatherCondition int

// Weather conditions.
const (
	WeatherSunny WeatherCondition = iota
	WeatherCloudy
	WeatherRainy
	WeatherSnowy
)

// Weather is a condition icon and temperature.
func Weather(condition func() WeatherCondition, temperature func() float64, unit string) ui.Element {
	c := ui.Current()
	ui.Effect(func() {
		if condition() < WeatherSunny || condition() > WeatherSnowy || !finite(temperature()) || unit == "" {
			panic("display: Weather needs a condition, finite temperature and unit")
		}
	})
	t := ui.Untrack(c.Theme)
	locale := formatLocale()
	names := [...]string{"sun", "cloud", "cloud-rain", "snowflake"}
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		ui.Icon(icon.Must(names[condition()])).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.TextColor(s.Palette.Accent)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(func() string { return formatNumberLocale(locale, temperature()) + unit }).Style(s.FontWeight(s.Bold))
	})
}
