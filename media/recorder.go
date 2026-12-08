package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Take is a Recorder's state.
type Take uint8

const (
	Idle Take = iota
	Recording
	Paused
	takeCount
)

// RecorderOptions tune a Recorder.
type RecorderOptions struct {
	Record, Pause, Resume, Stop string
}

// Recorder records, pauses and stops with level and time.
func Recorder(label string, state *Take, level float64, o RecorderOptions) ui.Element {
	c := ui.Current()
	if label == "" || state == nil || *state >= takeCount || !(level >= 0 && level <= 1) {
		panic(fmt.Sprintf("media: Recorder %q needs a label, a known state and a level from 0 to 1", label))
	}
	def(&o.Record, "Record")
	def(&o.Pause, "Pause")
	def(&o.Resume, "Resume")
	def(&o.Stop, "Stop")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label)
	st := host(state)
	// 计时住在一个信号里：录着的时候由帧循环每秒（其实是每帧）刷新，
	// 暂停时停在那儿，停下时归零。
	var banked time.Duration
	var since time.Time
	took := ui.NewSignal[time.Duration](0)
	var loop *ui.FrameLoop
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if st.Peek() != Recording {
			return false
		}
		took.Set(banked + f.Now.Sub(since))
		return true
	})
	ui.Watch(st.Get, func(v, was Take) {
		now := c.Now()
		if was == Recording {
			banked += now.Sub(since)
		}
		if v == Idle {
			kit.Log("Recorder", "length", "seconds", banked.Seconds())
			banked = 0
		}
		took.Set(banked)
		if v == Recording {
			since = now
			loop.Start()
			return
		}
		loop.Stop()
	})
	var dot, meter, main, stop ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			dot = ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.Radius(999), s.Background(s.Palette.Danger))
			meter = ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(t.Space(3)))
		})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			main = kit.Press(ui.ButtonBase().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			stop = kit.Press(ui.ButtonBase().Label(o.Stop).Tooltip(o.Stop).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
		})
	})
	act := func(to Take, event string) {
		st.Set(to)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Recorder", event)
	}
	main.OnClick(func() {
		if st.Peek() == Recording {
			act(Paused, "paused")
			return
		}
		act(Recording, "recording")
	})
	stop.OnClick(func() {
		if st.Peek() != Idle {
			act(Idle, "stopped")
		}
	})
	// 呼吸灯只在录制时闪：一条永动的循环值，按状态取用。
	pulse := ui.Loop(1200*time.Millisecond, ui.Linear)
	dot.Style(s.Opacity(func() float32 {
		if st.Get() != Recording {
			return 0.3
		}
		return 0.4 + 0.6*float32(math.Abs(math.Sin(math.Pi*float64(pulse.Get()))))
	}), ui.Animate(&ui.Transition{Animation: ui.Snappy}))
	meter.Children(func() {
		kit.Numeric(func() string { return clock(took.Get()) }).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold))
		feedback.LevelMeter(label, func() float64 { return level * float64(unit(st.Get() == Recording)) }).Style(s.Grow(1))
	})
	name := func() string {
		switch st.Get() {
		case Recording:
			return o.Pause
		case Paused:
			return o.Resume
		}
		return o.Record
	}
	glyph := func() *ui.SVG {
		if st.Get() == Recording {
			return icon.Must("pause")
		}
		return icon.Must("circle")
	}
	fg := func() s.Color {
		if st.Get() == Recording {
			return s.Palette.Text
		}
		return s.Palette.Danger
	}
	bg := func() s.Color {
		if st.Get() == Recording {
			return s.Palette.SurfaceHover
		}
		return s.Palette.Danger.Alpha(0.12)
	}
	main.Label(name).Tooltip(name).Style(s.TextColor(ui.AnimateColorTo(fg, ui.Snappy).Get), s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).
		Children(func() {
			ui.Icon(glyph).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
	stop.Disabled(func() bool { return st.Get() == Idle }).Children(func() {
		ui.Icon(icon.Must("square")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	return root
}
