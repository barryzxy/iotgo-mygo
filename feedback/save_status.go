package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SaveStatusOptions tune a SaveStatus; empty copy reads English.
type SaveStatusOptions struct {
	Saving, Saved string
}

// SaveStatus cross-fades a saving spinner to a saved check.
func SaveStatus(saving func() bool, o SaveStatusOptions) ui.Element {
	c := ui.Current()
	if o.Saving == "" {
		o.Saving = "Saving…"
	}
	if o.Saved == "" {
		o.Saved = "Saved"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start), s.TextColor(s.Palette.TextMuted)).Role(ui.RoleStatus).
		Label(func() string {
			if saving() {
				return o.Saving
			}
			return o.Saved
		})
	return root.Children(func() {
		ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(saving, func() {
				Spinner(o.Saving, SpinnerOptions{Size: SpinSmall}).Style(fadeExit).Key("spin")
			}, func() {
				check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)).Key("saved")
				kit.Arrive(check, s.Transform{Scale: 0.4}, 0).Style(fadeExit)
			})
		})
		ui.Text(func() string {
			if saving() {
				return o.Saving
			}
			return o.Saved
		}).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
	})
}
