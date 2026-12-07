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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return c.Now() })
	starts := ui.Local(root, "starts", func() int { return 0 })
	was := ui.Local(root, "was", func() bool { return false })
	now := c.Now()
	if *running && !*was {
		*since = now
		*starts++
	}
	*was = *running
	word, left := o.Ready, time.Duration(0)
	if *running {
		in := now.Sub(*since) % total
		switch {
		case in < o.Inhale:
			word, left = o.In, o.Inhale-in
		case in < o.Inhale+o.Hold:
			word, left = o.Held, o.Inhale+o.Hold-in
		default:
			word, left = o.Out, total-in
		}
		frac := left % time.Second
		if frac == 0 {
			frac = time.Second
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(frac + time.Millisecond)
	}
	root.Children(func() {
		size := t.Space(44)
		orb := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		// One sequence key: a stop eases home.
		frames := []ui.Keyframe{{Value: 0.55}, {At: 600 * time.Millisecond, Value: 0.55, Ease: ui.EaseOut}}
		run := ui.KeyframeOptions{Run: uint64(2**starts + 1)}
		if *running {
			frames = []ui.Keyframe{{Value: 0.55}, {At: o.Inhale, Value: 1, Ease: ui.EaseInOut},
				{At: o.Inhale + o.Hold, Value: 1}, {At: total, Value: 0.55, Ease: ui.EaseInOut}}
			run = ui.KeyframeOptions{Run: uint64(2 * *starts), Repeat: ui.RepeatForever}
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		k := orb.Keyframes("breath", frames, run)
		orb.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
			p.FillPath(ring(cx, cy, rr*k), s.Palette.Accent.Alpha(0.1))
			p.FillPath(ring(cx, cy, rr*k*0.78), s.Palette.Accent.Alpha(0.16))
			p.FillPath(ring(cx, cy, rr*k*0.56), s.Palette.Accent.Alpha(0.85))
		}))
		orb.Children(func() {
			if *running {
				secs := int64((left + time.Second - 1) / time.Second)
				// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprint(secs)).Style(s.FontSize(t.Rem(1.3)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			}
		})
		// Own scope: caller words never meet the button key.
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(word)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(word).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), s.Transform{Y: t.Space(1)}, 0)
		})
		label, mark := o.Start, "play"
		if *running {
			label, mark = o.Stop, "square"
		}
		c.Key("toggle")
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph(mark, 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *running, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*running = !*running
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("Breathe", "running", "on", *running)
		})
	})
	return root
}
