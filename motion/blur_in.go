package motion

import (
	"github.com/egoist/mygo/ui"
)

// BlurIn sharpens content from a blur on first build.
func BlurIn(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: BlurIn needs content")
	}
	d := ui.Untrack(c.Theme).Space(8)
	k := enterOnce()
	root := ui.Box()
	root.Blur(func() float64 { return float64(d * (1 - k.Get())) })
	return root.Children(content)
}
