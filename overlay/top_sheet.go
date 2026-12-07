package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopSheetOptions tune a TopSheet.
type TopSheetOptions struct {
	// Close names the close button.
	Close string
}

// TopSheet is a panel dropping from the top.
func TopSheet(title string, open *bool, o TopSheetOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: TopSheet %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box()
	place := func(back ui.Element) ui.Element {
		back.Style(s.Align(s.Start))
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Column().Style(s.Grow(1), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(3)))
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	if side(open, title, place, s.Transform{Y: -t.Space(24)}, func() {
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		heading(title, o.Close).OnClick(func() {
			*open = false
			root.SetChanged()
		})
		content()
	}) {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "TopSheet"); opened {
		sound.Play(sound.Open)
	}
	return root
}
