package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StaggerOptions tune a Stagger.
type StaggerOptions struct {
	// Step delays each item after the one before; 40 ms.
	Step time.Duration
}

// Stagger builds n items, each arriving a step later.
func Stagger(n int, item func(i int), o StaggerOptions) ui.Element {
	c := ui.Current()
	if n < 0 || item == nil || o.Step < 0 {
		panic("motion: Stagger needs n ≥ 0, an item and a positive Step")
	}
	if o.Step == 0 {
		o.Step = 40 * time.Millisecond
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	start := ui.Local(root, "start", func() time.Time { return c.Now() })
	return root.Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			w := ui.Box()
			delay := ui.Local(w, "delay", func() time.Duration {
				// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
				// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
				return max(start.Add(time.Duration(i)*o.Step).Sub(c.Now()), 0)
			})
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			k := w.Keyframes("crychic.in", arrive, ui.KeyframeOptions{Delay: *delay})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			w.Style(ui.LiveOpacity(k)).Translate(0, (1-k)*t.Space(2)).Children(func() { item(i) })
		}
	})
}
