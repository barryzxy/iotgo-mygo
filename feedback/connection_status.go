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

func connectionLook(st Connection, o ConnectionStatusOptions) (text string, tint s.Color) {
	switch st {
	case Online:
		return o.Online, s.Palette.Success
	case Reconnecting:
		return o.Reconnecting, s.Palette.Warning
	case Offline:
		return o.Offline, s.Palette.TextMuted
	default:
		panic("feedback: unknown Connection")
	}
}

// ConnectionStatus is a colored dot and text; reconnecting pulses.
func ConnectionStatus(state func() Connection, o ConnectionStatusOptions) ui.Element {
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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(2)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).
		Label(func() string { text, _ := connectionLook(state(), o); return text })
	return root.Children(func() {
		ui.DynamicOn(state, func(st Connection) {
			text, tint := connectionLook(st, o)
			d := t.Space(2)
			dot := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.Radius(999))
			dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get))
			if st == Reconnecting {
				pulse := ui.Loop(time.Second, ui.Bounce(ui.EaseInOut))
				dot.Style(ui.LiveOpacity(func() float32 { return 0.35 + 0.65*pulse.Get() }))
			}
			ui.Text(text).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		})
	})
}
