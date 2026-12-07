package health

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartRateOptions word the card; Zones name resting, fat burn, cardio.
type HeartRateOptions struct {
	Title, Unit, Range string
	Zones              [3]string
}

// HeartRate beats at bpm over a line of recent samples.
func HeartRate(bpm int, samples []int, o HeartRateOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Heart rate")
	if bpm < 20 || bpm > 250 || len(samples) < 2 {
		panic(fmt.Sprintf("health: HeartRate %q needs 20 to 250 bpm and two or more samples, got %d", o.Title, bpm))
	}
	lo, hi := samples[0], samples[0]
	values := make([]float64, len(samples))
	for i, s := range samples {
		if s < 20 || s > 250 {
			panic(fmt.Sprintf("health: HeartRate %q sample %d is %d bpm", o.Title, i, s))
		}
		lo, hi = min(lo, s), max(hi, s)
		values[i] = float64(s)
	}
	def(&o.Unit, "bpm")
	def(&o.Range, "%d–%d bpm")
	for i, z := range [...]string{"Resting", "Fat burn", "Cardio"} {
		def(&o.Zones[i], z)
	}
	t := c.Theme()
	zone, ink := 0, style.Palette.Success
	switch {
	case bpm >= 140:
		zone, ink = 2, style.Palette.Danger
	case bpm >= 100:
		zone, ink = 1, style.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(style.Palette.Danger.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			beat := ui.Box().Style(style.Width(t.Space(11)), style.Height(t.Space(11))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Danger.Alpha(0.12)), style.TextColor(style.Palette.Danger))
			beat.Children(func() {
				g := glyph("heart", 22)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				v := float64(g.Loop("beat", time.Duration(float64(time.Minute)/float64(bpm)), ui.Linear))
				k := 1 + 0.2*float32(math.Max(0, 1-v*5))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				g.Scale(k, k)
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(bpm)).Style(style.FontSize(t.Rem(1.6)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Unit).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true))
				})
			})
			kit.Chip(o.Zones[zone], ink)
		})
		trend(values, float64(lo)-5, float64(hi)+5, style.Palette.Danger, t.Space(20), math.NaN())
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(o.Range, lo, hi)).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
	})
	return root
}
