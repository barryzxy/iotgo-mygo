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
func SaveStatus(saving bool, o SaveStatusOptions) ui.Element {
	c := ui.Current()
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
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start), s.TextColor(s.Palette.TextMuted)).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if saving {
				Spinner(o.Saving, SpinnerOptions{Size: SpinSmall}).Transition(fade).Key("spin")
				return
			}
			check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)).Key("saved")
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(check, s.Transform{Scale: 0.4}, 0).Transition(fade)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
	})
}
