package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldDeleteOptions tune the hold time, drain speed, tremble and shape.
type HoldDeleteOptions struct {
	// Hold is how long the press must last to fire; zero uses 1.5s.
	Hold time.Duration
	// Rewind is how fast the fill drains when released, 0..100; zero uses 60.
	Rewind float32
	// Shake is how hard the icon trembles near the end, 0..100; zero uses 50.
	Shake float32
	// Corner is the pill radius; zero uses 20.
	Corner float32
	// Label overrides the idle text; empty uses "Delete".
	Label string
}

// holdDeleteState carries the fill latch across frames on the button.
type holdDeleteState struct {
	fill    float32
	last    time.Time
	deleted time.Time
}

// holdDeleteReset is how long the button stays "Deleted" before re-arming.
const holdDeleteReset = 1600 * time.Millisecond

// HoldDelete is a destructive button that needs a long press: the pill fills
// while held, the icon trembles near completion, releasing early drains it, and
// onDelete fires once when the hold finishes. It then reads "Deleted" briefly.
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

	// TODO(mygo 1.0): .Radius(o.Corner) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Box().Style(s.Width(156), s.Height(40)).Style(s.Radius(o.Corner), s.Background(s.Palette.Surface), s.Overflow(s.Clip), s.Cursor(s.CursorPointer))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(pill, "crychic.holddelete", func() holdDeleteState {
		return holdDeleteState{last: c.Now()}
	})
	now := c.Now()
	dt := float32(min(max(now.Sub(st.last).Seconds(), 0), 0.1))
	st.last = now
	done := !st.deleted.IsZero()
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	switch {
	case done:
		if now.Sub(st.deleted) >= holdDeleteReset {
			st.deleted, st.fill, done = time.Time{}, 0, false
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(holdDeleteReset - now.Sub(st.deleted))
		}
	case pill.Pressed():
		st.fill = min(st.fill+dt/float32(o.Hold.Seconds()), 1)
		if st.fill >= 1 {
			st.deleted, done = now, true
			if onDelete != nil {
				onDelete()
			}
		}
	case st.fill > 0:
		st.fill = max(st.fill-dt/(2-1.9*o.Rewind/100), 0)
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if !done && (st.fill > 0 || pill.Pressed()) {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	fill := st.fill
	if done {
		fill = 1
	}

	pill.Draw(kit.Inside(o.Corner, func(p *ui.Painter, r ui.Rect) {
		if fill > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, s.Palette.Danger.Alpha(0.14), 0)
		}
	}))
	if done {
		pill.Label("deleted")
	} else {
		pill.Label(o.Label)
	}
	pill.Children(func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Align(s.Center), s.Justify(s.Center), s.Gap(7)).Children(func() {
			name := "trash"
			text := o.Label
			if done {
				name, text = "check", "Deleted"
			}
			sym := ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
			if near := (fill - 0.7) / 0.3; near > 0 && !done {
				// Tremble harder as the hold nears its end; scale 0..100 to degrees.
				amp := o.Shake / 100 * 14 * near
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				sym.Style(s.Rotate(amp * float32(math.Sin(float64(now.UnixNano())/1e9*48))))
			}
			ui.Text(text).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(s.Palette.Danger), s.SingleLine(true))
		})
	})
	return pill
}
