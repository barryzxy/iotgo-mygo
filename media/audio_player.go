package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Clip holds one note per beat; zero rests.
type Clip struct {
	Notes []float64
	Beat  time.Duration
}

// AudioPlayerOptions tune an AudioPlayer.
type AudioPlayerOptions struct {
	Play, Seek string
}

// AudioPlayer plays a synthesized clip with play, seek and time.
func AudioPlayer(label string, clip Clip, pos *time.Duration, playing *bool, o AudioPlayerOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(clip.Notes) == 0 || clip.Beat <= 0 || playing == nil {
		panic(fmt.Sprintf("media: AudioPlayer %q needs a label, notes, a beat and state", label))
	}
	for _, hz := range clip.Notes {
		if hz != 0 && !(hz >= 20 && hz <= 20000) {
			panic(fmt.Sprintf("media: AudioPlayer %q notes must be 0 or 20–20000 Hz", label))
		}
	}
	total := clip.Beat * time.Duration(len(clip.Notes))
	if pos == nil || *pos < 0 || *pos > total {
		panic(fmt.Sprintf("media: AudioPlayer %q needs a position within the clip", label))
	}
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Label(label)
	// 播放键与时钟共用同一对指针，两边都用 host 镜像，谁的写入都能被对面看见。
	on := host(playing)
	at := advance(root, pos, total, playing, "AudioPlayer")
	beat := ui.NewSignal[int](-1)
	sing := func(d time.Duration) {
		if i := min(int(d/clip.Beat), len(clip.Notes)-1); i != beat.Peek() {
			beat.Set(i)
			if hz := clip.Notes[i]; hz > 0 {
				sound.PlayNote(hz)
			}
		}
	}
	ui.Watch(at.Get, func(v, _ time.Duration) {
		if on.Peek() {
			sing(v)
		}
	})
	// 停了就忘掉上一个音符，再按播放时从头响。
	ui.Watch(on.Get, func(v, _ bool) {
		if !v {
			beat.Set(-1)
		}
	})
	return kit.Arrive(root, s.Transform{}, 0).Children(func() {
		playHead(root, on, o.Play, t.Space(10))
		SeekBar(o.Seek, pos, total, total, SeekBarOptions{Step: clip.Beat}).Style(s.Grow(1)).OnChange(func() {
			root.SetChanged()
			beat.Set(-1)
			if on.Peek() {
				sing(at.Peek())
			}
		})
	})
}
