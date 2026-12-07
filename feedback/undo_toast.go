package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoToastOptions tune an UndoToast.
type UndoToastOptions struct {
	// Undo labels the button; "Undo" when empty.
	Undo string
	// Close names the close button; "Close" when empty.
	Close string
	// For is how long it shows; 5 s when zero.
	For time.Duration
}

// UndoToast is a toast with Undo and a countdown ring.
func UndoToast(message string, open *bool, o UndoToastOptions) (root, undo ui.Element) {
	c := ui.Current()
	if message == "" || open == nil || o.For < 0 {
		panic("feedback: UndoToast needs a message, open state and a positive For")
	}
	if o.Undo == "" {
		o.Undo = "Undo"
	}
	if o.Close == "" {
		o.Close = "Close"
	}
	if o.For == 0 {
		o.For = 5 * time.Second
	}
	t := c.Theme()
	root = ui.Column().Style(s.Align(s.Start))
	root.Children(func() {
		if !*open {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("toast")
		card := toastFace(ui.Row()).Style(s.Align(s.Center)).Role(ui.RoleStatus).Label(message)
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		ends := ui.Local(card, "ends", func() time.Time { return c.Now().Add(o.For) })
		if !c.Now().Before(*ends) {
			*open = false
			root.SetChanged()
			kit.Log("UndoToast", "expired")
			return
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		c.After(ends.Sub(c.Now()))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(card, s.Transform{Y: t.Space(4)}, 0).Transition(ui.ElementTransition{Exit: &ui.Motion{X: t.Space(10)}})
		card.Children(func() {
			d, w := t.Space(5), t.Space(0.5)
			ui.Box().Size(d, d).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				left := float32(max(ends.Sub(p.Now()), 0)) / float32(o.For)
				if left > 0 {
					p.AnimationFrame()
				}
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
				var ring, arc ui.Path
				p.StrokePath(ring.Circle(cx, cy, rad), w, s.Palette.Border)
				p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, left), w, s.Palette.Accent) })
			})
			ui.Text(message).Style(s.Grow(1))
			undo = button(o.Undo, false)
			if kit.Clicked(undo, sound.Tap) {
				*open = false
				root.SetChanged()
				kit.Log("UndoToast", "undone")
			}
			if kit.Clicked(closer(o.Close), sound.Close) {
				*open = false
				root.SetChanged()
				kit.Log("UndoToast", "closed")
			}
		})
	})
	return root, undo
}
