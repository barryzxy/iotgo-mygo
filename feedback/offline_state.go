package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OfflineStateOptions tune an OfflineState; empty copy reads English.
type OfflineStateOptions struct {
	Title, Text, Retry string
}

// OfflineState is a pulsing offline icon, message and Retry.
func OfflineState(o OfflineStateOptions) (root, retry ui.Element) {
	if o.Title == "" {
		o.Title = "You are offline"
	}
	if o.Text == "" {
		o.Text = "Check your connection, then try again."
	}
	if o.Retry == "" {
		o.Retry = "Retry"
	}
	root, retry = state(icon.Must("wifi-off"), s.Palette.TextMuted, o.Title, o.Text, o.Retry, true, func(i ui.Element) {
		pulse := ui.Loop(1600*time.Millisecond, ui.Bounce(ui.EaseInOut))
		i.Style(ui.LiveOpacity(func() float32 { return 0.45 + 0.55*pulse.Get() }))
	})
	kit.Click(retry, sound.Tap, func() {
		kit.Log("OfflineState", "retry")
	})
	return root, retry
}
