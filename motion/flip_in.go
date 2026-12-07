package motion

import s "github.com/egoist/mygo/style"

import "github.com/egoist/mygo/ui"

// FlipIn turns content in about its top edge.
func FlipIn(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: FlipIn needs content")
	}
	// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
	root := ui.Box().Style(s.Origin(0.5, 0))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := root.Keyframes("crychic.in", arrive)
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.Perspective)
	// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.RotateX), with s.Perspective
	return root.RotateX(-90 * (1 - k)).Perspective(c.Theme().Space(200)).Style(ui.LiveOpacity(k)).Children(content)
}
