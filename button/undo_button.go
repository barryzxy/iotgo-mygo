package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoButtonOptions tune an UndoButton.
type UndoButtonOptions struct {
	// Duration is the time before committing.
	Duration time.Duration
}

// UndoButton drains a ring before committing or undoing.
func UndoButton(label string, o UndoButtonOptions) ui.Element {
	c := ui.Current()
	if o.Duration < 0 {
		panic("button: UndoButton duration must be positive")
	}
	if o.Duration == 0 {
		o.Duration = 3 * time.Second
	}

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	done := ui.Local(root, "done", func() bool { return false })
	started := ui.Local(root, "started", func() time.Time { return c.Now() })
	root.Disabled(*done)
	progress := float32(0)
	if !*done {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		progress = root.Keyframes("drain", []ui.Keyframe{{Value: 1}, {At: o.Duration, Value: 0, Ease: ui.Linear}})
		if remaining := o.Duration - c.Now().Sub(*started); remaining > 0 {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(remaining)
		}
	}
	// TODO(mygo 1.0): this handler changes *done, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*done = true
		sound.Play(sound.Close)
		kit.Log("UndoButton", "undone")
	})
	if !*done && c.Now().Sub(*started) >= o.Duration {
		*done = true
		root.SetChanged()
		kit.Log("UndoButton", "committed")
	}
	return root.Children(func() {
		ring := ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ring.Draw(func(p *ui.Painter, r ui.Rect) {
			if progress > 0 {
				circle := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, 6)
				p.StrokePath(circle.Trim(0, progress), 1.5, s.Palette.Accent)
			}
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
}
