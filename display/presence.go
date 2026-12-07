package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Presence is a status dot and caller's label.
)

func Presence(status PresenceStatus, label string) ui.Element {
	c := ui.Current()
	if status < PresenceOffline || status > PresenceBusy || label == "" {
		panic("display: Presence needs a status and label")
	}
	t := c.Theme()
	color := s.Palette.TextMuted
	switch status {
	case PresenceOnline:
		color = s.Palette.Success
	case PresenceAway:
		color = s.Palette.Warning
	case PresenceBusy:
		color = s.Palette.Danger
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
		ui.Text(label).ContentTransition(ui.ContentTransition{})
	})
}
