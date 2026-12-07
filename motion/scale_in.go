package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScaleIn grows content in from 0.9 on first build.
func ScaleIn(content func()) ui.Element {
	if content == nil {
		panic("motion: ScaleIn needs content")
	}
	k := enterOnce()
	root := ui.Box()
	scale := func() float32 { return 0.9 + 0.1*k.Get() }
	return root.Style(s.ScaleX(scale), s.ScaleY(scale), ui.LiveOpacity(k.Get)).Children(content)
}
