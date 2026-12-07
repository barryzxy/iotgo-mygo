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
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, width, title, &dimmed, func() {
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		heading(title, o.Close).OnClick(func() {
			*open = false
			root.SetChanged()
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
				})
			})
		}
	}).Dismissed() {
		if o.KeepOpen && dimmed {
			// The kernel took the press on the dim as a close; putting *open back is
			// how this frame says to keep one. Nothing is reported and no cue plays,
			// because as far as this frame goes the dialog never went away. The
			// Escape key is not that press, so it still puts the dialog away.
			*open = true
		} else {
			root.SetChanged()
		}
	}
	switch opened, closed := moved(root, *open, "Modal"); {
	case opened:
		sound.Play(sound.Open)
	case closed:
		sound.Play(sound.Close)
	}
	return root
}
