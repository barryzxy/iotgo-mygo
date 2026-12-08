package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PiPBoxOptions tune a PiPBox.
type PiPBoxOptions struct {
	Height float32
}

// PiPBox is thrown to a corner, 0 to 3.
func PiPBox(label string, corner *int, o PiPBoxOptions, content func()) ui.Element {
	if label == "" || corner == nil || content == nil || !valid(*corner, 4) || !finite(o.Height) || o.Height < 0 {
		panic(fmt.Sprintf("overlay: PiPBox %q needs a corner 0..3, a finite height and content", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	h := o.Height
	if h == 0 {
		h = t.Space(80)
	}
	pad, bw, bh := t.Space(3), t.Space(40), t.Space(24)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(h), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	drag := ui.NewSignal(ui.Point{})
	held := ui.NewSignal(false)
	room := ui.Rect{}
	roomFn := func() ui.Rect {
		area := root.LayoutBounds()
		return ui.Rect{X: pad, Y: pad, W: max(0, area.W-bw-2*pad), H: max(0, area.H-bh-2*pad)}
	}
	spot := func(room ui.Rect, i int) ui.Point {
		p := ui.Point{X: room.X, Y: room.Y}
		if i%2 == 1 {
			p.X += room.W
		}
		if i >= 2 {
			p.Y += room.H
		}
		return p
	}
	nearest := func(room ui.Rect, p ui.Point) ui.Point {
		best := spot(room, 0)
		for i := 1; i < 4; i++ {
			if s := spot(room, i); dist(s, p) < dist(best, p) {
				best = s
			}
		}
		return best
	}
	land := func(i int) {
		room := roomFn()
		*corner = i
		drag.Set(spot(room, i))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("PiPBox", "corner", "index", i)
	}
	nudge := func(delta int) {
		to := *corner + delta
		switch delta {
		case -1:
			to = *corner &^ 1
		case 1:
			to = *corner | 1
		case -2:
			to = *corner % 2
		case 2:
			to = *corner%2 + 2
		}
		if to != *corner && valid(to, 4) {
			land(to)
		}
	}
	// The host's corner and the room's settled size are plain values, so
	// the box is parked on the ui clock rather than in a body that runs
	// once. A drag in flight is left alone: the pointer owns the box then.
	followHost(func() [3]float32 {
		r := roomFn()
		return [3]float32{float32(*corner), r.W, r.H}
	}, func(k, was [3]float32) {
		if k == was || held.Peek() {
			return
		}
		room = roomFn()
		drag.Set(spot(room, int(k[0])))
	})
	root.Children(func() {
		box := ui.ButtonBase().Label(label).Style(style.Position(style.Absolute), style.Left(func() float32 { return drag.Get().X }), style.Top(func() float32 { return drag.Get().Y }), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), style.Overflow(style.Clip), style.Width(bw), style.Height(bh))
		box.Draggable(drag, ui.DraggableOptions{
			Snap:      func(p ui.Point) ui.Point { return nearest(roomFn(), p) },
			Bounds:    &room,
			Animation: ui.Bouncy,
			Dragging:  held,
			OnSettle: func(p ui.Point) {
				r := roomFn()
				for i := range 4 {
					if p == spot(r, i) && i != *corner {
						land(i)
					}
				}
			},
		})
		box.OnShortcut(0, ui.KeyLeft, func() { nudge(-1) })
		box.OnShortcut(0, ui.KeyRight, func() { nudge(1) })
		box.OnShortcut(0, ui.KeyUp, func() { nudge(-2) })
		box.OnShortcut(0, ui.KeyDown, func() { nudge(2) })
		box.Children(content)
	})
	return root
}
