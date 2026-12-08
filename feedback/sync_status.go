package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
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

func syncLook(st SyncState, o SyncStatusOptions) (text, glyph string, tint s.Color) {
	switch st {
	case Synced:
		return o.Synced, "cloud-check", s.Palette.Success
	case Syncing:
		return o.Syncing, "refresh-cw", s.Palette.Accent
	case SyncFailed:
		return o.Failed, "cloud-alert", s.Palette.Danger
	default:
		panic("feedback: unknown SyncState")
	}
}

// SyncStatus is a sync icon and text; syncing spins.
func SyncStatus(state func() SyncState, o SyncStatusOptions) ui.Element {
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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start)).Role(ui.RoleStatus).
		Label(func() string { text, _, _ := syncLook(state(), o); return text })
	return root.Children(func() {
		ui.DynamicOn(state, func(st SyncState) {
			text, glyph, tint := syncLook(st, o)
			i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			i.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return tint }, quick).Get))
			if st == Syncing {
				spin := ui.Loop(time.Second, ui.Linear)
				i.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
			}
			ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
		})
	})
}
