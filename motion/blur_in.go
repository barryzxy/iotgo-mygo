package motion

import "github.com/egoist/mygo/ui"

// BlurIn sharpens content from a blur on first build.
func BlurIn(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: BlurIn needs content")
	}
	root := ui.Box()
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	if k := root.Keyframes("crychic.in", arrive); k < 1 {
		root.Blur(c.Theme().Space(2) * (1 - k))
	}
	return root.Children(content)
}
