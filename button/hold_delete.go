package button

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldDeleteOptions tune the hold time, drain speed, tremble and shape.
type HoldDeleteOptions struct {
	Hold   time.Duration
	Rewind float32
	Shake  float32
	Corner float32
	Label  string
}

const holdDeleteReset = 1600 * time.Millisecond

// HoldDelete is a destructive button that needs a long press.
func HoldDelete(onDelete func(), o HoldDeleteOptions) ui.Element {
	c := ui.Current()
	if o.Hold <= 0 {
		o.Hold = 1500 * time.Millisecond
	}
	if o.Rewind == 0 {
		o.Rewind = 60
	}
	if o.Shake == 0 {
		o.Shake = 50
	}
	if o.Corner == 0 {
		o.Corner = 20
	}
	if o.Label == "" {
		o.Label = "Delete"
	}
	pressed := ui.NewSignal(false)
	started := ui.NewSignal(time.Time{})
	deletedAt := ui.NewSignal(time.Time{})

	fill := ui.AnimateTo(func() float32 {
		if !deletedAt.Get().IsZero() {
			return 1
		}
		if !pressed.Get() {
			return 0
		}
		elapsed := c.Now().Sub(started.Get())
		if elapsed >= o.Hold {
			return 1
		}
		return float32(elapsed) / float32(o.Hold)
	}, ui.Animation{Duration: o.Hold, Ease: ui.Linear})

	// Two waits, each a Watch of one deadline, because both write a signal and
	// a write belongs to an apply rather than to an Effect.
	//
	// The notice of a finished hold folds back to the trash on its own.
	ui.Watch(func() time.Time {
		at := deletedAt.Get()
		if at.IsZero() {
			return time.Time{}
		}
		return at.Add(holdDeleteReset)
	}, func(due, _ time.Time) {
		if due.IsZero() {
			return
		}
		reset := func() { deletedAt.Set(time.Time{}) }
		wait := due.Sub(c.Now())
		if wait <= 0 {
			reset()
			return
		}
		ui.OnCleanup(c.After(wait, reset))
	})
	// A hold kept for the whole span deletes, once, and no later frame undoes
	// what the app was told of.
	ui.Watch(func() time.Time {
		if !pressed.Get() || !deletedAt.Get().IsZero() {
			return time.Time{}
		}
		return started.Get().Add(o.Hold)
	}, func(due, _ time.Time) {
		if due.IsZero() {
			return
		}
		fire := func() {
			if !pressed.Peek() || !deletedAt.Peek().IsZero() {
				return
			}
			deletedAt.Set(c.Now())
			if onDelete != nil {
				onDelete()
			}
		}
		wait := due.Sub(c.Now())
		if wait <= 0 {
			fire()
			return
		}
		ui.OnCleanup(c.After(wait, fire))
	})

	pill := textBase(o.Label).Style(
		s.Width(156), s.Height(40), s.Radius(o.Corner),
		s.Background(s.Palette.Surface), s.Overflow(s.Clip),
	)
	pill.Label(func() string {
		if !deletedAt.Get().IsZero() {
			return "deleted"
		}
		return o.Label
	})
	pill.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if deletedAt.Get().IsZero() {
				pressed.Set(true)
				started.Set(c.Now())
			}
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})
	pill.Draw(kit.Inside(o.Corner, func(p *ui.Painter, r ui.Rect) {
		fl := fill.Get()
		if !deletedAt.Get().IsZero() {
			fl = 1
		}
		if fl > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fl, H: r.H}, s.Palette.Danger.Alpha(0.14), 0)
		}
	}))
	return pill.Children(func() {
		// The row follows what the pill is: a body reads a signal once, and the
		// trash has to become a check when the hold is over.
		ui.Row().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Align(s.Center), s.Justify(s.Center), s.Gap(7)).Children(func() {
			ui.Show(func() bool { return deletedAt.Get().IsZero() }, func() {
				// The trash trembles as the fill nears full: the angle is
				// worked out as it is drawn, which is what the frames of the
				// fill are there for.
				ui.Icon(icon.Must("trash")).Style(
					s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Danger),
					s.Rotate(func() float32 {
						near := (fill.Get() - 0.7) / 0.3
						if near <= 0 {
							return 0
						}
						return o.Shake / 100 * 14 * near * float32(math.Sin(float64(c.Now().UnixNano())/1e9*48))
					}),
				)
			}, func() {
				ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Danger))
			})
			ui.Text(func() string {
				if deletedAt.Get().IsZero() {
					return o.Label
				}
				return "deleted"
			}).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(s.Palette.Danger), s.SingleLine(true))
		})
	})
}
