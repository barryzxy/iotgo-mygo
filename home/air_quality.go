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
	t := ui.Untrack(c.Theme)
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
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(3))).Children(func() {
			size := t.Space(26)
			dial := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			// grow sweeps the ring in on mount; share settles at the index's arc.
			grow := ui.Keyframes([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
			})
			share := ui.AnimateTo(func() float32 { return min(1, float32(aqi)/300) }, ui.Smooth)
			dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				k := grow.Get() * share.Get()
				w := t.Space(2)
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
				p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
				if k > 0.005 {
					p.StrokePath(arc(cx, cy, rr, 0, 360*k), w, ink)
				}
			}))
			dial.Children(func() {
				ui.Column().Style(style.Align(style.Center)).Children(func() {
					kit.Numeric(fmt.Sprint(aqi)).Style(style.FontSize(t.Rem(1.5)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					kit.Muted(o.Index).Style(style.FontSize(t.Rem(0.66)), style.NoShrink(true))
				})
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(2))).Children(func() {
				ui.Row().Children(func() {
					chip := ui.Row().Style(style.NoShrink(true), style.Padding(t.Space(0.5), t.Space(2.5)), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Key(band)
					kit.Arrive(chip, style.Transform{Scale: 0.8}, 0).Children(func() {
						ui.Text(o.Bands[band]).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				})
				grid := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(1.5)))
				grid.Children(func() {
					for i, p := range o.Pollutants {
						cell := ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(0.25)), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
						kit.Stagger(grid, cell, i).Children(func() {
							kit.Muted(p.Name).Style(style.FontSize(t.Rem(0.66)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
								ui.Text(p.Value).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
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
