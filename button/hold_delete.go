package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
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
func HoldDelete(c *ui.Context, onDelete func(), o HoldDeleteOptions) ui.Element {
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
	t := c.Theme()

	pill := ui.Box(c).Size(156, 40).Radius(o.Corner).Background(t.Surface).Clip().
		Cursor(ui.CursorPointer)
	st := ui.Local(pill, "crychic.holddelete", func() holdDeleteState {
		return holdDeleteState{last: c.Now()}
	})
	now := c.Now()
	dt := float32(min(max(now.Sub(st.last).Seconds(), 0), 0.1))
	st.last = now
	done := !st.deleted.IsZero()
	switch {
	case done:
		if now.Sub(st.deleted) >= holdDeleteReset {
			st.deleted, st.fill, done = time.Time{}, 0, false
		} else {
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
	if !done && (st.fill > 0 || pill.Pressed()) {
		c.AnimationFrame()
	}
	fill := st.fill
	if done {
		fill = 1
	}

	pill.Draw(kit.Inside(o.Corner, func(p *ui.Painter, r ui.Rect) {
		if fill > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, t.Danger.Alpha(0.14), 0)
		}
	}))
	if done {
		pill.Label("deleted")
	} else {
		pill.Label(o.Label)
	}
	pill.Children(func() {
		ui.Row(c).WidthPercent(100).HeightPercent(100).Center().Gap(7).Children(func() {
			name := "trash"
			text := o.Label
			if done {
				name, text = "check", "Deleted"
			}
			sym := ui.Icon(c, icon.Must(name)).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.Danger)
			if near := (fill - 0.7) / 0.3; near > 0 && !done {
				// Tremble harder as the hold nears its end; scale 0..100 to degrees.
				amp := o.Shake / 100 * 14 * near
				sym.Rotate(amp * float32(math.Sin(float64(now.UnixNano())/1e9*48)))
			}
			ui.Text(c, text).FontSize(14).FontWeight(500).TextColor(t.Danger).SingleLine()
		})
	})
	return pill
}
