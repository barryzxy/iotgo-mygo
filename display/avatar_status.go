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
	t := ui.Untrack(c.Theme)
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
		dot := ui.Box().Style(s.Position(s.Absolute), s.Bottom(0), s.Right(0), s.Radius(999), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background)).Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5)))
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return color }, ui.Snappy).Get))
	})
}
