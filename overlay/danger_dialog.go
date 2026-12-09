package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DangerDialogOptions tune a DangerDialog.
type DangerDialogOptions struct {
	Cancel, Confirm string
	// Confirmed runs as the confirm button is clicked, before the dialog
	// closes. 同 ConfirmDialogOptions.Confirmed：OnClick 只有一个槽位。
	Confirmed func()
	// Closed runs when the panel came down, confirmed or not — the cleanup
	// hook for a host that keeps a target beside the open flag.
	Closed func()
}

// DangerDialog confirms a destructive action in the danger color.
func DangerDialog(title, text string, open *bool, o DangerDialogOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: DangerDialog %q needs open", title))
	}
	def(&o.Cancel, "Cancel")
	def(&o.Confirm, "Delete")
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), t.Space(100), dialogOpts{Label: title}, func() {
		ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
			badge := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Danger.Alpha(0.12)))
			kit.Arrive(badge, s.Transform{Scale: 0.6}, 0).Children(func() {
				ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
			})
			ui.Column().Style(s.Grow(1), s.Gap(t.Space(1.5))).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
				kit.Muted(text)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			kit.Click(button.Ghost(o.Cancel), sound.Tap, func() {
				openSig.Choose()
				root.SetChanged()
			})
			confirm = button.Destructive(o.Confirm)
			kit.Click(confirm, sound.Delete, func() {
				// 同 ConfirmDialog：答案经 Options 交出去，这条不报 root。
				openSig.Choose()
				kit.Log("DangerDialog", "confirmed")
				if o.Confirmed != nil {
					o.Confirmed()
				}
			})
		})
	})
	moved(openSig.Signal, "DangerDialog", func() { sound.Play(sound.Warning) }, o.Closed)
	return root, confirm
}
