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
	t := c.Theme()
	root := ui.Box()
	place := func(back ui.Element) ui.Element {
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(4)))
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if side(open, title, place, s.Transform{Y: t.Space(24)}, func() {
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		heading(title, o.Close).OnClick(func() {
			*open = false
			root.SetChanged()
		})
		ui.Column().Style(s.Width(s.Fill), s.Grow(1)).Children(content)
	}) {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "FullscreenModal"); opened {
		sound.Play(sound.Open)
	}
	return root
}
