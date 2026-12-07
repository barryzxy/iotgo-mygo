package motion

import "github.com/egoist/mygo/ui"

// CrossFade shows a or b, fading one into the other.
func CrossFade(showB *ui.Signal[bool], a, b func()) ui.Element {
	if showB == nil || a == nil || b == nil {
		panic("motion: CrossFade needs a signal and two contents")
	}
	return ui.Box().Children(func() {
		ui.DynamicOn(showB.Get, func(on bool) {
			w := ui.Box().Style(crossFade).Key(on)
			if on {
				w.Children(b)
			} else {
				w.Children(a)
			}
		})
	})
}
