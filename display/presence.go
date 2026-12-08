package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Presence is a status dot and caller's label.
func Presence(status func() PresenceStatus, label func() string) ui.Element {
	c := ui.Current()
	st, text := status(), label()
	if st < PresenceOffline || st > PresenceBusy || text == "" {
		panic("display: Presence needs a status and label")
	}
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			switch status() {
			case PresenceOnline:
				return s.Palette.Success
			case PresenceAway:
				return s.Palette.Warning
			case PresenceBusy:
				return s.Palette.Danger
			default:
				return s.Palette.TextMuted
			}
		}, ui.Snappy).Get))
		ui.Text(label).ContentTransition(ui.ContentTransition{})
	})
}
