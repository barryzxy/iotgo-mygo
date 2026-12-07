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
	t := c.Theme()
	// TODO(mygo 1.0): .Border(s.Palette.Danger.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	armed := ui.Local(root, "armed", func() bool { return false })
	typed := ui.Local(root, "typed", func() string { return "" })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(s.Palette.Danger.Alpha(0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.BorderColor(s.Palette.
			Danger.Alpha(0.3)), s.Background(s.Palette.
			Danger.Alpha(0.05)), s.TextColor(s.Palette.
			Danger), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				glyph("shield-alert", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		row := func(title, note string, action func()) {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Children(func() {
				// TODO(mygo 1.0): .MinWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(t.Space(40)), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(note).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
				})
				action()
			})
		}
		row(o.Transfer, o.TransferNote, func() {
			b := outline(fmt.Sprintf(o.Label, o.TransferAction, account), o.TransferAction, "arrow-left-right", s.Palette.Text)
			// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*action = "transfer"
				root.SetChanged()
				sound.Play(sound.Warning)
				kit.Log("DangerZone", "transfer")
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		row(o.Delete, o.DeleteNote, func() {
			b := outline(fmt.Sprintf(o.Label, o.DeleteAction, account), o.DeleteAction, "trash-2", s.Palette.Danger).Disabled(*armed)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !*armed {
				*armed, *typed = true, ""
				sound.Play(sound.Warning)
				kit.Log("DangerZone", "armed")
			}
		})
		if !*armed {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("confirm")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3), t.Space(4), t.Space(4), t.Space(4)), s.Background(s.Palette.
			Danger.Alpha(0.05)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
			field(fmt.Sprintf(o.Confirm, account), "keyboard", typed, false)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
				cancel := outline(o.Cancel, o.Cancel, "", s.Palette.Text)
				// TODO(mygo 1.0): this handler changes *armed, *typed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				cancel.OnClick(func() {
					*armed, *typed = false, ""
					sound.Play(sound.Close)
					kit.Log("DangerZone", "cancelled")
				})
				ok := *typed == account
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				forever := kit.Press(ui.ButtonBase().Label(o.Forever).Style(s.Padding(t.Space(2), t.Space(3.5)), s.Radius(t.Radius)).Disabled(!ok))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				forever.Background(forever.AnimateColor("bg", t.Danger.Mix(t.Text, 0.15*unit(forever.Hovered())), ui.Snappy)).
					TextColor(s.Palette.AccentText).Children(func() { content(o.Forever, "trash-2") })
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if forever.Clicked() && ok {
					*action, *armed, *typed = "delete", false, ""
					root.SetChanged()
					sound.Play(sound.Delete)
					kit.Log("DangerZone", "deleted")
				}
			})
		})
	})
	return root
}
