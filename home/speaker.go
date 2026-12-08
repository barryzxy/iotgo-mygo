package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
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
	t := ui.Untrack(c.Theme)
	playingSig := ptr(playing)
	volumeSig := ptr(volume)
	// The equalizer's beat loops only while playing, so a paused speaker asks for no frames.
	beat := ui.Loop(900*time.Millisecond, ui.Linear)
	ui.Watch(playingSig.Get, func(on, _ bool) {
		if on {
			beat.Play([]ui.Keyframe{{At: 0, Value: 0}, {At: 900 * time.Millisecond, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else {
			beat.Stop()
		}
	})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
			glyph("speaker", 14)
			ui.Text(name).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Room != "" {
				ui.Text(o.Room).Style(s.FontSize(t.Rem(0.72)), s.MinWidth(0), s.SingleLine(true))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			art := ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
				Accent))
			art.Children(func() {
				// The cover is host data; nil falls back to the note glyph.
				if tr.Art != nil {
					ui.Image(tr.Art).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					glyph("music", 22)
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(tr.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if tr.Artist != "" {
					kit.Muted(tr.Artist).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
			eq := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true))
			on := ui.AnimateTo(func() float32 { return unit(playingSig.Get()) }, ui.Smooth)
			eq.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				// Still when paused: the height binds to on, and the beat only runs while playing.
				ov := on.Get()
				bv := beat.Get()
				w := r.W / 5
				for i := 0; i < 3; i++ {
					h := 0.25 + 0.75*ov*float32(math.Abs(math.Sin(math.Pi*(float64(bv)+float64(i)/3))))
					p.Fill(ui.Rect{X: r.X + float32(i)*2*w, Y: r.Y + r.H*(1-h), W: w, H: r.H * h}, s.Palette.Accent, w/2)
				}
			}))
			b := round(func() string {
				if playingSig.Get() {
					return o.Pause
				}
				return o.Play
			}, func() string {
				if playingSig.Get() {
					return "pause"
				}
				return "play"
			}, t.Space(11), s.Palette.Accent, s.Palette.AccentText).Key("play")
			b.OnClick(func() {
				playingSig.Set(!playingSig.Get())
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Speaker", "playing", "on", playingSig.Get())
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Icon(func() *ui.SVG {
				switch v := volumeSig.Get(); {
				case v == 0:
					return icon.Must("volume-x")
				case v < 0.5:
					return icon.Must("volume-1")
				}
				return icon.Must("volume-2")
			}).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{}).Key("volmark")
			slider := ui.Slider(volumeSig, 0, 1).Step(0.05).Label(o.Volume).Style(s.Grow(1), s.MinWidth(0)).Key("volume")
			slider.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Speaker", "volume", "percent", int(math.Round(volumeSig.Get()*100)))
			})
		})
	})
	return root
}
