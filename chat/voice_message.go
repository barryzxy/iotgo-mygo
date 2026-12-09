package chat

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/media"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceMessageOptions name the actions.
type VoiceMessageOptions struct {
	Play, Pause, Waveform string
}

// VoiceMessage is play, a waveform and the time left.
func VoiceMessage(label string, levels []float64, length time.Duration, playing *bool, o VoiceMessageOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(levels) == 0 || length <= 0 || playing == nil {
		panic(fmt.Sprintf("chat: VoiceMessage %q needs a label, levels, a length and playing", label))
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	def(&o.Waveform, "Waveform")
	t := ui.Untrack(c.Theme)
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Width(t.Space(70))).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// 播放状态归宿主，进度归这里：一个心跳每 50ms 把进度往前推，读它的都跟着走。
	running := host(playing)
	// 计时器自己维护的状态：beat 在装配期就先跑一拍，写上走 OwnedWrite 报备。
	pos := ui.NewSignal[time.Duration](0).OwnedWrite()
	last := ui.NewSignal[time.Time](time.Time{}).OwnedWrite()
	var beat func()
	beat = func() {
		if running.Peek() {
			now := c.Now()
			if last.Peek().IsZero() {
				if pos.Peek() >= length {
					pos.Set(0)
				}
				last.Set(now)
			} else {
				p := min(length, pos.Peek()+now.Sub(last.Peek()))
				pos.Set(p)
				last.Set(now)
				if p >= length {
					running.Set(false)
					last.Set(time.Time{})
					kit.Log("VoiceMessage", "ended")
				}
			}
		}
		c.After(50*time.Millisecond, beat)
	}
	beat()
	left := func() time.Duration {
		return (length - pos.Get() + time.Second - 1) / time.Second * time.Second
	}
	name := func() string {
		if running.Get() {
			return o.Pause
		}
		return o.Play
	}
	var toggle ui.Element
	root.Children(func() {
		toggle = kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
		tHot := wireHover(toggle)
		toggle.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(tHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(func() *ui.SVG {
				if running.Get() {
					return icon.Must("pause")
				}
				return icon.Must("play")
			}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		media.Waveform(o.Waveform, levels, func() float64 { return float64(pos.Get()) / float64(length) }, media.WaveformOptions{Height: t.Space(8)}).Style(s.Grow(1))
		kit.Numeric(func() string { return clock(left()) }).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
	})
	toggle.OnClick(func() {
		running.Set(!running.Peek())
		sound.Play(sound.Toggle)
		kit.Log("VoiceMessage", "playing", running.Peek())
	})
	return root
}
