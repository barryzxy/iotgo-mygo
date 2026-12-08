package choice

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarRatingOptions tune a StarRating.
type StarRatingOptions struct {
	// Max is the number of stars; 5 when zero.
	Max int
}

var bounce = []ui.Keyframe{{Value: 1}, {At: 120 * time.Millisecond, Value: 1.3, Ease: ui.EaseOut}, {At: 360 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}

// StarRating is previewing stars; the chosen star bounces.
func StarRating(label string, value *int, o StarRatingOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 5
	}
	if label == "" || value == nil || o.Max < 1 || *value < 0 || *value > o.Max {
		panic("choice: StarRating needs a label and a value from 0 to Max")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.AlignSelf(s.Start)).Focusable().Label(label).Role(ui.RoleSlider)
	runs := ui.NewSignal(uint64(0))
	hover := ui.NewSignal(-1)
	bounceAnim := ui.Keyframes(bounce)
	set := func(v int) {
		v = min(o.Max, max(0, v))
		if v != *value {
			*value = v
			runs.Set(runs.Get() + 1)
			bounceAnim.Play(bounce)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("StarRating", "rated", "value", v)
		}
	}
	forth, back := ui.KeyRight, ui.KeyLeft
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		forth, back = back, forth
	}
	root.OnShortcut(0, forth, func() { set(*value + 1) })
	root.OnShortcut(0, ui.KeyUp, func() { set(*value + 1) })
	root.OnShortcut(0, back, func() { set(*value - 1) })
	root.OnShortcut(0, ui.KeyDown, func() { set(*value - 1) })
	root.OnShortcut(0, ui.KeyHome, func() { set(0) })
	root.OnShortcut(0, ui.KeyEnd, func() { set(o.Max) })
	root.Range(0, float64(o.Max), float64(*value)).Step(1)
	return root.Children(func() {
		for i := range o.Max {
			idx := i
			star := ui.Box().Style(s.Width(t.Rem(1.5)), s.Height(t.Rem(1.5)), s.Cursor(s.CursorPointer)).Key(i)
			star.OnHover(func(in bool) {
				if in {
					hover.Set(idx)
				} else if hover.Get() == idx {
					hover.Set(-1)
				}
			})
			star.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind != ui.PointerPress || ev.Button != 0 {
					return
				}
				if *value == idx+1 {
					set(0)
				} else {
					set(idx + 1)
				}
				root.Focus()
			})
			ui.Show(func() bool { return idx == *value-1 && runs.Get() > 0 }, func() {
				star.Style(s.ScaleX(func() float32 { return bounceAnim.Get() }), s.ScaleY(func() float32 { return bounceAnim.Get() }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
			})
			// Draw 不跟信号：effect 盯着悬停位，指针一动就重画这颗星。
			ui.Effect(func() { _ = hover.Get(); star.Repaint() })
			star.Draw(func(p *ui.Painter, r ui.Rect) {
				filled, col := idx < *value, s.Palette.Warning
				if h := hover.Peek(); h >= 0 {
					filled, col = idx <= h, s.Palette.Warning.Alpha(0.6)
				}
				if filled {
					p.FillPath(starPath(r), col)
				} else {
					p.StrokePath(starPath(r), 1.2, s.Palette.TextMuted)
				}
			})
		}
	})
}

// starPath is a five-pointed star in r.
func starPath(r ui.Rect) *ui.Path {
	var path ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H/2+r.H*0.04
	for i := range 10 {
		rad := r.W * 0.48
		if i%2 == 1 {
			rad = r.W * 0.2
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}
