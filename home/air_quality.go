package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pollutant is one reading; Value shows as given.
type Pollutant struct{ Name, Value, Unit string }

// AirQualityOptions word the card; Bands are good, moderate, poor, hazardous.
type AirQualityOptions struct {
	Title, Index string
	Bands        [4]string
	Pollutants   []Pollutant
}

// AirQuality shows the air quality index on a ring.
func AirQuality(aqi int, o AirQualityOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Air quality")
	def(&o.Index, "AQI")
	if aqi < 0 || aqi > 500 {
		panic(fmt.Sprintf("home: AirQuality %q needs an index of 0 to 500, got %d", o.Title, aqi))
	}
	names := make([]string, len(o.Pollutants))
	for i, p := range o.Pollutants {
		if strings.TrimSpace(p.Value) == "" {
			panic(fmt.Sprintf("home: AirQuality pollutant %q needs a value", p.Name))
		}
		names[i] = p.Name
	}
	unique("AirQuality", names)
	for i, s := range [...]string{"Good", "Moderate", "Poor", "Hazardous"} {
		def(&o.Bands[i], s)
	}
	t := c.Theme()
	band := 0
	switch {
	case aqi > 200:
		band = 3
	case aqi > 100:
		band = 2
	case aqi > 50:
		band = 1
	}
	ink := [4]style.Color{style.Palette.Success, style.Palette.Warning, style.Palette.Danger, t.Danger.Mix(t.Text, 0.3)}[band]
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("wind", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(3))).Children(func() {
			size := t.Space(26)
			dial := ui.Box().Size(size, size).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := dial.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := grow * dial.AnimateTo("share", min(1, float32(aqi)/300), ui.Smooth)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			col := dial.AnimateColor("ink", ink, ui.Snappy)
			dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				w := t.Space(2)
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
				p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
				if k > 0.005 {
					p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, col)
				}
			}))
			dial.Children(func() {
				ui.Column().Style(style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(aqi)).Style(style.FontSize(t.Rem(1.5)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Index).Style(style.FontSize(t.Rem(0.66)), style.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(2))).Children(func() {
				ui.Row().Children(func() {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(band)
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := ui.Row().Style(style.NoShrink(true), style.Padding(t.Space(0.5), t.Space(2.5)), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(chip, style.Transform{Scale: 0.8}, 0).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Bands[band]).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(1.5)))
				grid.Children(func() {
					for i, p := range o.Pollutants {
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(0.25)), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
						kit.Stagger(grid, cell, i).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(p.Name).Style(style.FontSize(t.Rem(0.66)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(p.Value).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(p.Unit).Style(style.FontSize(t.Rem(0.6)), style.NoShrink(true), style.MaxWidth(t.Space(12)), style.SingleLine(true))
							})
						})
					}
				})
			})
		})
	})
	return root
}
