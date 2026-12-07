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
}

// Modal is a titled dialog scaling in over a dim.
func Modal(title string, open *bool, o ModalOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := c.Theme()
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	root := ui.Box()
	var dimmed bool
	var openSig *ui.Signal[bool]
	openSig = dialog(root, open, width, title, &dimmed, func() {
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
	onClosed(openSig, func() {
		if o.KeepOpen && dimmed {
			dimmed = false
			openSig.Set(true)
		} else {
			root.SetChanged()
		}
	})
	wireMoved(openSig, "Modal")
	return root
}
