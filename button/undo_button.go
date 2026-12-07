package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoButtonOptions tune an UndoButton.
type UndoButtonOptions struct {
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

	done := ui.NewSignal(false)
	started := ui.NewSignal(c.Now())
	progress := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 1}, {At: o.Duration, Value: 0, Ease: ui.Linear}})

	// A commit that comes of itself is timed by a Watch: writing `done` belongs
	// to an apply rather than to an Effect.
	ui.Watch(func() time.Time {
		if done.Get() {
			return time.Time{}
		}
		return started.Get().Add(o.Duration)
	}, func(due, _ time.Time) {
		if due.IsZero() {
			return
		}
		commit := func() {
			if done.Peek() {
				return
			}
			done.Set(true)
			kit.Log("UndoButton", "committed")
		}
		wait := due.Sub(c.Now())
		if wait <= 0 {
			commit()
			return
		}
		ui.OnCleanup(c.After(wait, commit))
	})

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).Disabled(func() bool { return done.Get() })
	root.OnClick(func() {
		done.Set(true)
		progress.Stop()
		sound.Play(sound.Close)
		kit.Log("UndoButton", "undone")
	})
	return root.Children(func() {
		ring := ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Draw(func(p *ui.Painter, r ui.Rect) {
			if done.Peek() {
				return
			}
			pv := progress.Peek()
			if pv > 0 {
				circle := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, 6)
				p.StrokePath(circle.Trim(0, pv), 1.5, s.Palette.Accent)
			}
		})
		// The ring is painted again as the count runs down: a Draw reads what
		// it is handed and follows nothing of itself.
		ui.Effect(func() {
			if done.Get() {
				return
			}
			progress.Get()
			ring.Repaint()
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
}
