package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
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
}

// Modal is a titled dialog scaling in over a dim.
func Modal(c *ui.Context, title string, open *bool, o ModalOptions, content func()) ui.Element {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Modal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := c.Theme()
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	root := ui.Box(c)
	if dialog(c, open, width, func() {
		if heading(c, title, o.Close).Clicked() {
			*open = false
			root.SetChanged()
		}
		content()
		switch {
		case o.Footer != nil:
			o.Footer()
		case o.Confirm != "":
			tone := t.Accent
			if o.Danger {
				tone = t.Danger
			}
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				if primary(c, o.Confirm, tone, t.AccentText).Clicked() {
					*open = false
					root.SetChanged()
					if o.Danger {
						sound.Play(sound.Delete)
					} else {
						sound.Play(sound.Tap)
					}
					if o.Confirmed != nil {
						o.Confirmed()
					}
				}
			})
		}
	}).Dismissed() {
		root.SetChanged()
	}
	switch opened, closed := moved(root, *open, "Modal"); {
	case opened:
		sound.Play(sound.Open)
	case closed:
		sound.Play(sound.Close)
	}
	return root
}
