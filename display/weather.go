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
func Weather(condition WeatherCondition, temperature float64, unit string) ui.Element {
	c := ui.Current()
	if condition < WeatherSunny || condition > WeatherSnowy || !finite(temperature) || unit == "" {
		panic("display: Weather needs a condition, finite temperature and unit")
	}
	t := c.Theme()
	name := [...]string{"sun", "cloud", "cloud-rain", "snowflake"}[condition]
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		ui.Icon(icon.Must(name)).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.TextColor(s.Palette.Accent)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(formatNumber(temperature) + unit).Style(s.FontWeight(s.Bold))
	})
}
