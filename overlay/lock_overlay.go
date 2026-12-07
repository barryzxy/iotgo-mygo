package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockOverlayOptions tune a LockOverlay.
type LockOverlayOptions struct {
	Text, Unlock string
}

// LockOverlay blurs content under a locked panel until unlocked.
func LockOverlay(title string, locked *bool, o LockOverlayOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || locked == nil || content == nil {
		panic(fmt.Sprintf("overlay: LockOverlay %q needs locked and content", title))
	}
	def(&o.Unlock, "Unlock")
	t := c.Theme()
	root := ui.Box()
	cover(root, *locked, t.Space(1), content, func() {
		card(title, o.Text, "lock", func() {
			// TODO(mygo 1.0): this handler changes *locked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			primary(o.Unlock, s.Palette.Accent, s.Palette.AccentText).OnClick(func() {
				*locked = false
				root.SetChanged()
				sound.Play(sound.Success)
			})
		})
	})
	moved(root, *locked, "LockOverlay")
	return root
}
