package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RippleButton grows a ripple from the press point.
func RippleButton(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	x := ui.Local(root, "x", func() float32 { return 0 })
	y := ui.Local(root, "y", func() float32 { return 0 })
	armed := ui.Local(root, "armed", func() bool { return false })
	activated := ui.Local(root, "activated", func() bool { return false })
	run := ui.Local(root, "run", func() uint64 { return 0 })
	bounds := root.LayoutBounds()
	kit.Settle(root, []float32{bounds.W, bounds.H}, func() []float32 {
		b := root.LayoutBounds()
		return []float32{b.W, b.H}
	})
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	root.HandleInput(func(ev ui.InputEvent) bool {
		// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && !*armed {
				*armed = true
				*x, *y = ev.X, ev.Y
				return true
			}
		case ui.InputPointerMove:
			return *armed
		case ui.InputPointerUp:
			if *armed {
				*armed = false
				if ev.X >= 0 && ev.Y >= 0 && ev.X <= bounds.W && ev.Y <= bounds.H {
					*activated = true
				}
				return true
			}
		}
		return false
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if root.Clicked() || *activated {
		if !*activated {
			*x, *y = bounds.W/2, bounds.H/2
		}
		*activated = false
		*armed = false
		(*run)++
		sound.Play(sound.Tap)
	}
	if *run > 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		p := root.Keyframes("ripple", []ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Run: *run})
		root.Draw(kit.Inside(t.Radius, func(painter *ui.Painter, r ui.Rect) {
			if p < 1 {
				radius := max(r.W, r.H) * p
				circle := (&ui.Path{}).Circle(r.X+*x, r.Y+*y, radius)
				painter.FillPath(circle, s.Palette.Accent.Alpha(0.25*(1-p)))
			}
		}))
	}
	return root.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
