package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// PresenceStatus is a person's availability.
)

type PresenceStatus int

// Presence states.
const (
	PresenceOffline PresenceStatus = iota
	PresenceOnline
	PresenceAway
	PresenceBusy
)

// AvatarStatus adds an animated presence dot to an avatar.
func AvatarStatus(name string, image *ui.Bitmap, status PresenceStatus) ui.Element {
	c := ui.Current()
	if status < PresenceOffline || status > PresenceBusy {
		panic("display: AvatarStatus status out of range")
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
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		avatarCircle(name, image, t.Space(10))
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dot := ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Right(0), s.Radius(999), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background)).Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
	})
}
