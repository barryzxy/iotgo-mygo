package health

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BreatheOptions set the phase lengths and their words.
type BreatheOptions struct {
	Inhale, Hold, Exhale              time.Duration
	In, Held, Out, Ready, Start, Stop string
}

// Breathe grows and shrinks a circle with breath; cue Tap.
func Breathe(running *bool, o BreatheOptions) ui.Element {
	c := ui.Current()
	if o.Inhale == 0 {
		o.Inhale = 4 * time.Second
	}
	if o.Hold == 0 {
		o.Hold = 4 * time.Second
	}
	if o.Exhale == 0 {
		o.Exhale = 6 * time.Second
	}
	for _, d := range []time.Duration{o.Inhale, o.Hold, o.Exhale} {
		if d < time.Second || d > time.Minute {
			panic(fmt.Sprintf("health: Breathe phases need 1 to 60 s, got %v", d))
		}
	}
	if running == nil {
		panic("health: Breathe needs a running state")
	}
	def(&o.In, "Breathe in")
	def(&o.Held, "Hold")
	def(&o.Out, "Breathe out")
	def(&o.Ready, "Ready when you are")
	def(&o.Start, "Start")
	def(&o.Stop, "Stop")
	t := c.Theme()
	total := o.Inhale + o.Hold + o.Exhale
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// running 是宿主给的指针，但相位、圈径、按钮字样都要跟着它动，所以先在组件里
	// 落成信号，Watch 只负责把值抄回宿主（视图只装配一轮，改指针没人重画）。
	run := ptrBool(running)
	// word/secs 是从钟面抄出来的显示值；start 是这一次呼吸的起点，重启即重算相位。
	word := ui.NewSignal(o.Ready)
	secs := ui.NewSignal[int64](0)
	start := ui.NewSignal(c.Now())
	// restFrames 把圈停在静止位：旧写法靠换 Run 的奇偶重播，1.0 直接再 Play 一次。
	restFrames := []ui.Keyframe{{Value: 0.55}, {At: 600 * time.Millisecond, Value: 0.55, Ease: ui.EaseOut}}
	breathFrames := []ui.Keyframe{{Value: 0.55}, {At: o.Inhale, Value: 1, Ease: ui.EaseInOut},
		{At: o.Inhale + o.Hold, Value: 1}, {At: total, Value: 0.55, Ease: ui.EaseInOut}}
	breath := ui.Keyframes(restFrames)
	// sync 把当前钟面抄进两个显示值。只在帧回调里跑，读信号不建绑定（和事件处理一样）。
	sync := func() {
		in := c.Now().Sub(start.Get()) % total
		var left time.Duration
		switch {
		case in < o.Inhale:
			word.Set(o.In)
			left = o.Inhale - in
		case in < o.Inhale+o.Hold:
			word.Set(o.Held)
			left = o.Inhale + o.Hold - in
		default:
			word.Set(o.Out)
			left = total - in
		}
		secs.Set(int64((left + time.Second - 1) / time.Second))
	}
	// 旧写法是每帧重装配视图、顺手 c.After 半个秒；1.0 视图只装配一轮，推进得靠帧循环，
	// 而它一停就自己收摊，静止时不会替窗口留下多余的帧。
	clock := ui.OnFrame(func(f ui.Frame) bool {
		if !run.Peek() {
			return false
		}
		sync()
		return true
	})
	// Watch 的 apply 不参与跟踪，正好用来在开关时换动画、复位文案；首次装配也会跑一遍，
	// 所以宿主带着 running=true 挂上来也能立刻开始呼吸。
	ui.Watch(run.Get, func(on, _ bool) {
		if on {
			start.Set(c.Now())
			breath.Play(breathFrames, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			clock.Start()
		} else {
			clock.Stop()
			breath.Play(restFrames)
			word.Set(o.Ready)
			secs.Set(0)
		}
	})
	root.Children(func() {
		size := t.Space(44)
		orb := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		orb.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			k := breath.Peek()
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
			p.FillPath(ring(cx, cy, rr*k), s.Palette.Accent.Alpha(0.1))
			p.FillPath(ring(cx, cy, rr*k*0.78), s.Palette.Accent.Alpha(0.16))
			p.FillPath(ring(cx, cy, rr*k*0.56), s.Palette.Accent.Alpha(0.85))
		}))
		// 圈径是绘制时读的，动画值动了元素并不知道，靠 Effect 索要重绘；
		// 不用 LivePose，因为缩放会把里面的秒数一起放大。
		ui.Effect(func() { breath.Get(); orb.Repaint() })
		orb.Children(func() {
			ui.Show(run, func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(func() string { return fmt.Sprint(secs.Get()) }).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true}).Key("secs")
			})
		})
		// Own scope: caller words never meet the button key.
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// 文案换了要重播入场，所以按文案换 key 重建，而不是旧视图每轮自然重建。
			ui.DynamicOn(word.Get, func(w string) {
				kit.Arrive(ui.Text(w).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), s.Transform{Y: t.Space(1)}, 0).Key(w)
			})
		})
		label := ui.NewMemo(func() string {
			if run.Get() {
				return o.Stop
			}
			return o.Start
		})
		mark := ui.NewMemo(func() string {
			if run.Get() {
				return "square"
			}
			return "play"
		})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true))).Key("toggle")
		hot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hot.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(mark.Get, func(m string) { glyph(m, 14).Key(m) })
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			run.Set(!run.Get())
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("Breathe", "running", "on", run.Get())
		})
	})
	return root
}
