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
	// Confirmed runs as the confirm button is clicked, before the dialog
	// closes. 1.0 的 OnClick 是一个槽位，宿主再往返回的按钮上挂一个就把它顶掉，
	// 所以动作从选项进来，和 ModalOptions.Confirmed 一致。
	Confirmed func()
}

// ConfirmDialog asks with a title, text, Cancel and Confirm.
func ConfirmDialog(title, text string, open *bool, o ConfirmDialogOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: ConfirmDialog %q needs open", title))
	}
	def(&o.Cancel, "Cancel")
	def(&o.Confirm, "Confirm")
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), t.Space(100), dialogOpts{Label: title}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		kit.Muted(text)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			kit.Click(button.Ghost(o.Cancel), sound.Tap, func() {
				openSig.Choose()
				root.SetChanged()
			})
			confirm = button.Solid(o.Confirm)
			kit.Click(confirm, sound.Tap, func() {
				// 确认这条不报 root 的变化：答案已经经 Options 交给宿主了，
				// 0.x 这里也只落 open、不 SetChanged。dim 与 Escape 那条由底座报。
				openSig.Choose()
				kit.Log("ConfirmDialog", "confirmed")
				if o.Confirmed != nil {
					o.Confirmed()
				}
			})
		})
	})
	moved(openSig.Signal, "ConfirmDialog", func() { sound.Play(sound.Open) }, nil)
	return root, confirm
}
