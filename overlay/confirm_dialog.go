package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmDialogOptions tune a ConfirmDialog.
type ConfirmDialogOptions struct {
	Cancel, Confirm string
}

// ConfirmDialog asks with a title, text, Cancel and Confirm.
func ConfirmDialog(title, text string, open *bool, o ConfirmDialogOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: ConfirmDialog %q needs open", title))
	}
	def(&o.Cancel, "Cancel")
	def(&o.Confirm, "Confirm")
	t := c.Theme()
	root = ui.Box()
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(100), title, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		kit.Muted(text)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			button.Ghost(o.Cancel).OnClick(func() {
				*open = false
				root.SetChanged()
			})
			confirm = button.Solid(o.Confirm)
			confirm.OnClick(func() {
				*open = false
				kit.Log("ConfirmDialog", "confirmed")
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	if opened, _ := moved(root, *open, "ConfirmDialog"); opened {
		sound.Play(sound.Open)
	}
	return root, confirm
}
