package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FullscreenModalOptions tune a FullscreenModal.
type FullscreenModalOptions struct {
	// Close names the close button.
	Close string
}

// FullscreenModal fills the window and slides up.
func FullscreenModal(title string, open *bool, o FullscreenModalOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: FullscreenModal %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	place := func(back ui.Element) ui.Element {
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(4)))
	}
	var down *leaving
	down = side(root, open, title, place, s.Transform{Y: t.Space(24)}, func() {
		heading(title, o.Close).OnClick(func() {
			down.Choose()
			root.SetChanged()
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1)).Children(content)
	}, func() { root.SetChanged() })
	moved(down.Signal, "FullscreenModal", func() { sound.Play(sound.Open) }, nil)
	return root
}
