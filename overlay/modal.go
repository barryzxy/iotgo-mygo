package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalOptions tune a Modal.
type ModalOptions struct {
	// Close names the close button.
	Close string
	// Width is the panel's cap; the theme's when zero.
	Width float32
	// Confirm labels the dialog's action button.
	Confirm string
	// Danger paints that button in the danger tone.
	Danger bool
	// Confirmed runs when that button closes the dialog.
	Confirmed func()
	// Footer replaces the default button row.
	Footer func()
	// KeepOpen holds the dialog up when a click on the dim would put it
	// away, as a form whose answers are still being typed wants. The Escape
	// key, the close button and the confirm row still work. Options are
	// built every frame, so a dialog that may be put away once it is clean
	// says that here.
	KeepOpen bool
	// Closed runs when the panel came down, by any of the ways down. A
	// host that keeps a target beside the open flag clears it here: the
	// dismissal writes the flag, and a view assembled once never re-reads
	// it to notice.
	Closed func()
}

// Modal is a titled dialog scaling in over a dim.
func Modal(title string, open *bool, o ModalOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	root := ui.Box()
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), width, dialogOpts{
		Label: title,
		Hold:  func() bool { return o.KeepOpen },
		// Modal 自己用 wireMoved 播开与合两声，底座就别再加一个 Close：
		// Own 让它把收起这一声留给下面那条 moved。
		Own: true,
	}, func() {
		heading(title, o.Close).OnClick(func() {
			openSig.Set(false)
		})
		content()
		switch {
		case o.Footer != nil:
			o.Footer()
		case o.Confirm != "":
			tone := s.Palette.Accent
			if o.Danger {
				tone = s.Palette.Danger
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				primary(o.Confirm, tone, s.Palette.AccentText).OnClick(func() {
					openSig.Set(false)
					if o.Danger {
						sound.Play(sound.Delete)
					} else {
						sound.Play(sound.Tap)
					}
					if o.Confirmed != nil {
						o.Confirmed()
					}
				})
			})
		}
	})
	// 收起只报一次：背板（KeepOpen 时压根不关）、Escape、关闭按钮与确认行都落到
	// openSig 上，由这里统一通知宿主，别在各自的处理器里再 SetChanged 一遍。
	onClosed(openSig.Signal, func() {
		root.SetChanged()
		if o.Closed != nil {
			o.Closed()
		}
	})
	wireMoved(openSig.Signal, "Modal")
	return root
}
