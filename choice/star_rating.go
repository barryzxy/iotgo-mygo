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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.AlignSelf(s.Start)).Focusable().Label(label).Role(ui.RoleSlider)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	runs := ui.Local(root, "runs", func() uint64 { return 0 })
	set := func(v int) {
		v = min(o.Max, max(0, v))
		if v != *value {
			*value = v
			*runs++
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("StarRating", "rated", "value", v)
		}
	}
	forth, back := ui.KeyRight, ui.KeyLeft
	if c.Direction() == ui.RightToLeft {
		forth, back = back, forth
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case root.Shortcut(0, forth), root.Shortcut(0, ui.KeyUp):
		set(*value + 1)
	case root.Shortcut(0, back), root.Shortcut(0, ui.KeyDown):
		set(*value - 1)
	case root.Shortcut(0, ui.KeyHome):
		set(0)
	case root.Shortcut(0, ui.KeyEnd):
		set(o.Max)
	}
	root.Range(0, float64(o.Max), float64(*value)).Step(1)
	hover := -1
	return root.Children(func() {
		for i := range o.Max {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			star := ui.Box().Size(t.Rem(1.5), t.Rem(1.5)).Style(s.Cursor(s.CursorPointer))
			star.OnClick(func() {
				if *value == i+1 {
					set(0)
				} else {
					set(i + 1)
				}
				root.Focus()
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if star.Hovered() {
				hover = i
			}
			if i == *value-1 && *runs > 0 {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				k := star.Keyframes("bounce", bounce, ui.KeyframeOptions{Run: *runs})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				star.Scale(k, k)
			}
			star.Draw(func(p *ui.Painter, r ui.Rect) {
				filled, col := i < *value, s.Palette.Warning
				if hover >= 0 {
					filled, col = i <= hover, s.Palette.Warning.Alpha(0.6)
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
