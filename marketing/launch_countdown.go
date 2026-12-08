package marketing

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LaunchCountdownOptions word the countdown; Units name days to seconds.
type LaunchCountdownOptions struct {
	Title, Text, Live string
	Units             [4]string
}

// LaunchCountdown counts down to a launch.
func LaunchCountdown(launch time.Time, o LaunchCountdownOptions) ui.Element {
	c := ui.Current()
	def(&o.Live, "We're live")
	for i, d := range [4]string{"Days", "Hours", "Minutes", "Seconds"} {
		def(&o.Units[i], d)
	}
	if launch.IsZero() {
		panic(fmt.Sprintf("marketing: LaunchCountdown %q needs a launch time", o.Title))
	}
	t := c.Theme()
	secs := countdown(launch)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		kit.Arrive(tile("rocket", s.Palette.Accent, t.Space(12)).Style(s.Radius(999)), s.Transform{Y: t.Space(3), Scale: 0.7}, 0)
		heading(o.Title, o.Text)
		if secs == 0 {
			live := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.Background(s.Palette.
				Success.Alpha(0.14)), s.TextColor(s.Palette.
				Success)).Key("live")
			kit.Arrive(live, s.Transform{Scale: 0.6}, 0).Children(func() {
				glyph("circle-check", 18)
				ui.Text(o.Live).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			})
			return
		}
		values := [4]string{number(secs / 86400), fmt.Sprintf("%02d", secs/3600%24), fmt.Sprintf("%02d", secs/60%60), fmt.Sprintf("%02d", secs%60)}
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			for i, v := range values {
				cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.
					SurfaceHover))
				kit.Arrive(cell, s.Transform{Y: t.Space(2)}, time.Duration(i)*70*time.Millisecond).Children(func() {
					kit.Numeric(v).Style(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Muted(o.Units[i]).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		}).Key("tiles")
	})
	return root
}
