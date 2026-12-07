package health

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Session is one workout; zero Kilometers or HeartRate hide them.
type Session struct {
	Kind, Icon        string
	When              time.Time
	Minutes, Calories int
	Kilometers        float64
	HeartRate         int
}

// WorkoutOptions word the stats; Units are min to bpm.
type WorkoutOptions struct {
	Date, Time, Distance, Energy, Heart, Pace string
	Units                                     [6]string
}

// Workout shows a finished workout with its stats.
func Workout(s Session, o WorkoutOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(s.Kind) == "" || s.Icon == "" || s.When.IsZero() || s.Minutes < 1 || s.Calories < 0 || s.HeartRate < 0 ||
		!(s.Kilometers == 0 || s.Kilometers >= 0.01 && s.Kilometers < 1e4) || s.Minutes > 24*60 {
		panic(fmt.Sprintf("health: Workout %q needs an icon, a time, 1 to 1440 minutes and stats of 0 or more", s.Kind))
	}
	def(&o.Date, "Mon, Jan 2 · 15:04")
	def(&o.Time, "Time")
	def(&o.Distance, "Distance")
	def(&o.Energy, "Energy")
	def(&o.Heart, "Avg heart rate")
	def(&o.Pace, "Pace")
	for i, u := range [...]string{"min", "h", "km", "/km", "kcal", "bpm"} {
		def(&o.Units[i], u)
	}
	t := c.Theme()
	type stat struct{ name, value, unit, mark string }
	stats := []stat{{o.Time, fmt.Sprint(s.Minutes), o.Units[0], "timer"}}
	if s.Minutes >= 60 {
		stats[0] = stat{o.Time, fmt.Sprintf("%d:%02d", s.Minutes/60, s.Minutes%60), o.Units[1], "timer"}
	}
	if s.Kilometers > 0 {
		pace := int(math.Round(float64(s.Minutes) * 60 / s.Kilometers))
		stats = append(stats, stat{o.Distance, fmt.Sprintf("%.2f", s.Kilometers), o.Units[2], "route"},
			stat{o.Pace, fmt.Sprintf("%d'%02d\"", pace/60, pace%60), o.Units[3], "gauge"})
	}
	stats = append(stats, stat{o.Energy, number(s.Calories), o.Units[4], "flame"})
	if s.HeartRate > 0 {
		stats = append(stats, stat{o.Heart, fmt.Sprint(s.HeartRate), o.Units[5], "heart"})
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile(s.Icon, style.Palette.Success, t.Space(11)), style.Transform{Scale: 0.6, Rotate: -15}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(s.Kind).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(s.When.Format(o.Date)).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		grid.Children(func() {
			for i, st := range stats {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
				kit.Stagger(grid, cell, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
						glyph(st.mark, 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(st.name).Style(style.FontSize(t.Rem(0.68)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(st.value).Style(style.FontSize(t.Rem(1.1)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true)).ContentTransition(ui.ContentTransition{Numeric: true})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(st.unit).Style(style.FontSize(t.Rem(0.68)), style.NoShrink(true), style.MaxWidth(t.Space(12)), style.SingleLine(true))
					})
				})
			}
		})
	})
	return root
}
