package motion

import "github.com/egoist/mygo/ui"

// Presence scales and fades content in and out.
func Presence(shown bool, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Presence needs content")
	}
	t := c.Theme()
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	pop := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.95, Y: t.Space(2)},
		Exit: &ui.Motion{Scale: 0.95, Y: t.Space(2)}}
	return ui.Box().Children(func() {
		if shown {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Box().Transition(pop).Children(content)
		}
	})
}
