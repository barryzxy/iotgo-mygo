package feedback

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SyncState is synced, syncing or failed.
type SyncState uint8

// The three sync states.
const (
	Synced SyncState = iota
	Syncing
	SyncFailed
)

// SyncStatusOptions tune a SyncStatus; empty copy reads English.
type SyncStatusOptions struct {
	Synced, Syncing, Failed string
}

// SyncStatus is a sync icon and text; syncing spins.
func SyncStatus(state SyncState, o SyncStatusOptions) ui.Element {
	c := ui.Current()
	if o.Synced == "" {
		o.Synced = "Synced"
	}
	if o.Syncing == "" {
		o.Syncing = "Syncing"
	}
	if o.Failed == "" {
		o.Failed = "Sync failed"
	}
	t := c.Theme()
	var text, glyph string
	var tint s.Color
	switch state {
	case Synced:
		text, glyph, tint = o.Synced, "cloud-check", s.Palette.Success
	case Syncing:
		text, glyph, tint = o.Syncing, "refresh-cw", s.Palette.Accent
	case SyncFailed:
		text, glyph, tint = o.Failed, "cloud-alert", s.Palette.Danger
	default:
		panic("feedback: unknown SyncState")
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		i.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get))
		if state == Syncing {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			i.Style(s.Rotate(i.Loop("spin", time.Second, ui.Linear) * 360))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
	})
}
