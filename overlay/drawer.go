package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrawerOptions tune a Drawer.
type DrawerOptions struct {
	// Close names the close button.
	Close string
}

// Drawer is a side panel sliding in from the end.
func Drawer(title string, open *bool, o DrawerOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: Drawer %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	w, from := t.Space(80), t.Space(80)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		from = -from
	}
	place := func(back ui.Element) ui.Element {
		back.Style(s.Justify(s.End))
		// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Column().Style(s.Width(w), s.Height(s.Fill), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(3)))
	}
	var down *leaving
	down = side(root, open, title, place, s.Transform{X: from}, func() {
		heading(title, o.Close).OnClick(func() {
			down.Set(false)
		})
		content()
	}, func() { root.SetChanged() })
	wireMoved(down.Signal, "Drawer")
	return root
}
