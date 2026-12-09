package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DangerZoneOptions word the card; Confirm and Label are formats.
type DangerZoneOptions struct {
	Title, Transfer, TransferNote, TransferAction string
	Delete, DeleteNote, DeleteAction, Confirm     string
	Forever, Cancel, Label                        string
}

// DangerZone transfers or deletes an account; cue Warning, Delete.
func DangerZone(account string, action *string, o DangerZoneOptions) ui.Element {
	c := ui.Current()
	if account == "" || action == nil {
		panic(fmt.Sprintf("account: DangerZone %q needs an account and action", account))
	}
	def(&o.Title, "Danger zone")
	def(&o.Transfer, "Transfer ownership")
	def(&o.TransferNote, "Hand this workspace to another admin.")
	def(&o.TransferAction, "Transfer")
	def(&o.Delete, "Delete account")
	def(&o.DeleteNote, "Removes all data. This cannot be undone.")
	def(&o.DeleteAction, "Delete")
	def(&o.Confirm, "Type %s to confirm")
	def(&o.Forever, "Delete forever")
	def(&o.Cancel, "Cancel")
	def(&o.Label, "%s %s")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.5))).Role(ui.RoleGroup)
	armed := ui.NewSignal(false)
	typed := ui.NewSignal("")
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.BorderColor(s.Palette.
			Danger.Alpha(0.3)), s.Background(s.Palette.
			Danger.Alpha(0.05)), s.TextColor(s.Palette.
			Danger), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				glyph("shield-alert", 16)
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		row := func(title, note string, action func()) {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(t.Space(40)), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(title).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill))
					kit.Muted(note).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
				})
				action()
			})
		}
		row(o.Transfer, o.TransferNote, func() {
			b := outline(fmt.Sprintf(o.Label, o.TransferAction, account), o.TransferAction, "arrow-left-right", s.Palette.Text)
			b.OnClick(func() {
				*action = "transfer"
				root.SetChanged()
				sound.Play(sound.Warning)
				kit.Log("DangerZone", "transfer")
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		row(o.Delete, o.DeleteNote, func() {
			// Disabled 收取值函数：武装之后那颗按钮要立刻变灰，装配时读一次的话它
			// 会一直停在「可点」上（1.0 也会把这一读记成读一次就再也不跟）。
			b := outline(fmt.Sprintf(o.Label, o.DeleteAction, account), o.DeleteAction, "trash-2", s.Palette.Danger).Disabled(armed.Get)
			b.OnClick(func() {
				if !armed.Get() {
					armed.Set(true)
					typed.Set("")
					sound.Play(sound.Warning)
					kit.Log("DangerZone", "armed")
				}
			})
		})
		ui.Show(func() bool { return armed.Get() }, func() {
			panel := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3), t.Space(4), t.Space(4), t.Space(4)), s.Background(s.Palette.
				Danger.Alpha(0.05))).Key("confirm")
			kit.Arrive(panel, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
				fieldSignal(fmt.Sprintf(o.Confirm, account), "keyboard", typed, false)
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
					cancel := outline(o.Cancel, o.Cancel, "", s.Palette.Text)
					cancel.OnClick(func() {
						armed.Set(false)
						typed.Set("")
						sound.Play(sound.Close)
						kit.Log("DangerZone", "cancelled")
					})
					forever := kit.Press(ui.ButtonBase().Label(o.Forever).Style(s.Padding(t.Space(2), t.Space(3.5)), s.Radius(t.Radius)).
						Disabled(func() bool { return typed.Get() != account }))
					foreverHot := wireHover(forever)
					forever.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Danger.Mix(t.Text, 0.15*unit(foreverHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { content(o.Forever, "trash-2") })
					forever.OnClick(func() {
						if typed.Get() == account {
							*action = "delete"
							armed.Set(false)
							typed.Set("")
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("DangerZone", "deleted")
						}
					})
				})
			})
		})
	})
	return root
}
