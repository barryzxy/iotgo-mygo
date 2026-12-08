package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MetronomeOptions tune a Metronome.
type MetronomeOptions struct {
	// Min and Max bound tempo; defaults 40, 220.
	Min, Max float64
	// Tempo names the stepper, Play the button.
	Tempo, Play string
	// Format writes the tempo; "%.0f BPM" when empty.
	Format string
}

// Metronome swings an arm at bpm and ticks each beat.
func Metronome(label string, bpm *float64, playing *bool, o MetronomeOptions) ui.Element {
	c := ui.Current()
	if o.Min == 0 {
		o.Min = 40
	}
	if o.Max == 0 {
		o.Max = 220
	}
	if label == "" || playing == nil || bpm == nil || !(o.Min > 0 && o.Min < o.Max) || math.IsInf(o.Max, 0) ||
		!(*bpm >= o.Min && *bpm <= o.Max) {
		panic(fmt.Sprintf("media: Metronome %q needs a label, state and a tempo within 0 < Min < Max", label))
	}
	def(&o.Tempo, "Tempo")
	def(&o.Play, "Play")
	def(&o.Format, "%.0f BPM")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.Center)).Label(label)
	on := host(playing)
	tempo := host(bpm)
	period := func(b float64) time.Duration { return time.Duration(float64(time.Minute) / b) }
	// 落拍与摆手分成两条线：声音由定时器链一拍一拍排下去，减少动效时照样响；
	// 手臂由帧循环催着摆，只在播放且不要求减少动效时要帧，静止时不打扰窗口。
	var beat int
	var lastBeat time.Time
	var body ui.Element
	var swing *ui.FrameLoop
	beatNext := func() {}
	beatNext = func() {
		if !on.Peek() {
			return
		}
		beat++
		lastBeat = c.Now()
		sound.Play(sound.Tick)
		body.Repaint()
		c.After(period(tempo.Peek()), beatNext)
	}
	swing = ui.OnFrame(func(ui.Frame) bool {
		if !on.Peek() || c.Preferences().ReduceMotion {
			return false
		}
		body.Repaint()
		return true
	})
	ui.Watch(on.Get, func(v, _ bool) {
		if !v {
			beat, lastBeat = 0, time.Time{}
			swing.Stop()
			body.Repaint()
			return
		}
		beat, lastBeat = 0, c.Now()
		c.After(period(tempo.Peek()), beatNext)
		swing.Start()
		kit.Log("Metronome", "toggled", "playing", true)
	})
	return root.Children(func() {
		body = ui.Box().Style(s.Width(t.Space(24)), s.Height(t.Space(32))).Style(s.NoShrink(true))
		ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
			playHead(root, on, o.Play, t.Space(10))
			choice.Stepper(o.Tempo, bpm, o.Min, o.Max, 1, choice.StepperOptions{Format: o.Format}).OnChange(func() {
				root.SetChanged()
				kit.Log("Metronome", "tempo", "bpm", tempo.Peek())
			})
		})
		const swingAngle = 25
		body.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			// 姿态归 Draw 自己算：读 Peek 不记账，所以摆动时由这里催下一帧。
			turn := 0.0
			if on.Peek() {
				switch {
				case p.ReduceMotion() && beat%2 == 1:
					turn = -swingAngle
				case p.ReduceMotion():
					turn = swingAngle
				default:
					per := period(tempo.Peek())
					ph := 0.0
					if !lastBeat.IsZero() {
						ph = float64(p.Now().Sub(lastBeat)%per) / float64(per)
					}
					turn = swingAngle * math.Cos(math.Pi*ph)
					p.RepaintNext()
				}
			}
			var shell ui.Path
			shell.MoveTo(r.X+r.W*0.12, r.Y+r.H).LineTo(r.X+r.W*0.88, r.Y+r.H).LineTo(r.X+r.W*0.66, r.Y+r.H*0.04).
				LineTo(r.X+r.W*0.34, r.Y+r.H*0.04).Close()
			p.FillPath(&shell, s.Palette.Surface)
			p.StrokePath(&shell, 1, s.Palette.Border)
			px, py := r.X+r.W/2, r.Y+r.H*0.86
			a := turn * math.Pi / 180
			dx, dy := float32(math.Sin(a)), -float32(math.Cos(a))
			l := r.H * 0.78
			var arm ui.Path
			arm.MoveTo(px, py).LineTo(px+dx*l, py+dy*l)
			p.StrokePath(&arm, t.Space(0.5), s.Palette.Text)
			wx, wy, ws := px+dx*l*0.62, py+dy*l*0.62, t.Space(3)
			p.Fill(ui.Rect{X: wx - ws/2, Y: wy - ws/2, W: ws, H: ws}, s.Palette.Accent, ws*0.3)
			p.Fill(ui.Rect{X: px - t.Space(1), Y: py - t.Space(1), W: t.Space(2), H: t.Space(2)}, s.Palette.Text, t.Space(1))
		}))
	})
}
