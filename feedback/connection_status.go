package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Connection is online, reconnecting or offline.
type Connection uint8

// The three connection states.
const (
	Online Connection = iota
	Reconnecting
	Offline
)

// ConnectionStatusOptions tune a ConnectionStatus; empty copy reads English.
type ConnectionStatusOptions struct {
	Online, Reconnecting, Offline string
}

// ConnectionStatus is a colored dot and text; reconnecting pulses.
func ConnectionStatus(state Connection, o ConnectionStatusOptions) ui.Element {
	c := ui.Current()
	if o.Online == "" {
		o.Online = "Online"
	}
	if o.Reconnecting == "" {
		o.Reconnecting = "Reconnecting"
	}
	if o.Offline == "" {
		o.Offline = "Offline"
	}
	t := c.Theme()
	var text string
	var tint s.Color
	switch state {
	case Online:
		text, tint = o.Online, s.Palette.Success
	case Reconnecting:
		text, tint = o.Reconnecting, s.Palette.Warning
	case Offline:
		text, tint = o.Offline, s.Palette.TextMuted
	default:
		panic("feedback: unknown Connection")
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		d := t.Space(2)
		dot := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.Radius(999))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get))
		if state == Reconnecting {
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			dot.Style(ui.LiveOpacity(0.35 + 0.65*dot.Loop("pulse", time.Second, ui.Bounce(ui.EaseInOut))))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
	})
}
