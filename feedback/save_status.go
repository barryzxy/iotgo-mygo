package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// SaveStatusOptions tune a SaveStatus; empty copy reads English.
type SaveStatusOptions struct {
	Saving, Saved string
}

// SaveStatus cross-fades a saving spinner to a saved check.
func SaveStatus(c *ui.Context, saving bool, o SaveStatusOptions) ui.Element {
	if o.Saving == "" {
		o.Saving = "Saving…"
	}
	if o.Saved == "" {
		o.Saved = "Saved"
	}
	t := c.Theme()
	text := o.Saved
	if saving {
		text = o.Saving
	}
	root := ui.Row(c).Gap(t.Space(1.5)).AlignSelf(ui.Start).Role(ui.RoleStatus).Label(text).TextColor(t.TextMuted)
	return root.Children(func() {
		ui.Box(c).Size(theme.IconSizePx, theme.IconSizePx).Center().Children(func() {
			if saving {
				c.Key("spin")
				Spinner(c, o.Saving, SpinnerOptions{Size: SpinSmall}).Transition(fade)
				return
			}
			c.Key("saved")
			check := ui.Icon(c, icon.Must("check")).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.Success)
			kit.Arrive(check, ui.Pose{Scale: 0.4, Fade: 1}, 0).Transition(fade)
		})
		ui.Text(c, text).FontSize(t.Rem(0.85)).ContentTransition(ui.ContentTransition{})
	})
}
