package motion

import "github.com/egoist/mygo/ui"

// ScaleIn grows content in from 0.9 on first build.
func ScaleIn(content func()) ui.Element {
	if content == nil {
		panic("motion: ScaleIn needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("crychic.in", arrive)
	s := 0.9 + 0.1*k
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.Scale(s, s).Style(ui.LiveOpacity(k)).Children(content)
}
