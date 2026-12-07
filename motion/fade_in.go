package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var refade = replay(200*time.Millisecond, ui.EaseOut)

// FadeIn fades content in when built and when run changes.
func FadeIn(run *ui.Signal[uint64], content func()) ui.Element {
	if content == nil {
		panic("motion: FadeIn needs content")
	}
	fade := runFrames(run, refade)
	root := ui.Box()
	return root.Style(ui.LiveOpacity(fade.Get)).Children(content)
}
