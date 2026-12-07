package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Track is what plays; nil Art shows a note.
type Track struct {
	Title, Artist string
	Art           *ui.Bitmap
}

// SpeakerOptions word the speaker controls.
type SpeakerOptions struct{ Room, Play, Pause, Volume string }

// Speaker plays a track and sets volume; cue Tick.
func Speaker(name string, tr Track, playing *bool, volume *float64, o SpeakerOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || strings.TrimSpace(tr.Title) == "" || playing == nil || volume == nil || !(*volume >= 0 && *volume <= 1) {
		panic(fmt.Sprintf("home: Speaker %q needs a track title, a playing state and a volume of 0 to 1", name))
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	def(&o.Volume, "Volume")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
			glyph("speaker", 14)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(name).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Room != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Room).Style(s.FontSize(t.Rem(0.72)), s.MinWidth(0), s.SingleLine(true))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			art := ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
				Accent))
			art.Children(func() {
				if tr.Art != nil {
					ui.Image(tr.Art).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					glyph("music", 22)
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tr.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if tr.Artist != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(tr.Artist).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
			eq := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true))
			var beat float32
			if *playing {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				beat = eq.Loop("eq", 900*time.Millisecond, ui.Linear)
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			on := eq.AnimateTo("on", unit(*playing), ui.Smooth)
			eq.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				w := r.W / 5
				for i := 0; i < 3; i++ {
					h := 0.25 + 0.75*on*float32(math.Abs(math.Sin(math.Pi*(float64(beat)+float64(i)/3))))
					p.Fill(ui.Rect{X: r.X + float32(i)*2*w, Y: r.Y + r.H*(1-h), W: w, H: r.H * h}, s.Palette.Accent, w/2)
				}
			}))
			label, mark := o.Play, "play"
			if *playing {
				label, mark = o.Pause, "pause"
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("play")
			b := round(label, mark, t.Space(11), s.Palette.Accent, s.Palette.AccentText)
			// TODO(mygo 1.0): this handler changes *playing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*playing = !*playing
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Speaker", "playing", "on", *playing)
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			mark := "volume-2"
			switch {
			case *volume == 0:
				mark = "volume-x"
			case *volume < 0.5:
				mark = "volume-1"
			}
			c.Key(mark)
			glyph(mark, 16).Style(s.TextColor(s.Palette.TextMuted))
			slider := ui.Slider(volume, 0, 1).Step(0.05).Label(o.Volume).Style(s.Grow(1), s.MinWidth(0)).Key("volume")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			slider.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Speaker", "volume", "percent", int(math.Round(*volume*100)))
			})
		})
	})
	return root
}
