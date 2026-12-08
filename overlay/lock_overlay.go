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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	lockedSig := ptrBool(locked)
	cover(root, lockedSig, t.Space(1), content, func() {
		card(title, o.Text, "lock", func() {
			primary(o.Unlock, s.Palette.Accent, s.Palette.AccentText).OnClick(func() {
				lockedSig.Set(false)
				root.SetChanged()
				sound.Play(sound.Success)
			})
		})
	})
	moved(lockedSig, "LockOverlay", nil, nil)
	return root
}
