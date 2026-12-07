package motion

import (
	s "github.com/egoist/mygo/style"
	"time"

	"github.com/egoist/mygo/ui"
)

// Spinning turns content continuously.
func Spinning(content func()) ui.Element {
	if content == nil {
		panic("motion: Spinning needs content")
	}
	turn := ui.Loop(1600*time.Millisecond, ui.Linear)
	root := ui.Box()
	return root.Style(s.Rotate(func() float32 { return turn.Get() * 360 })).Children(content)
}
