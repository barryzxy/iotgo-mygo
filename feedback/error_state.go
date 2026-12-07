package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorStateOptions tune an ErrorState.
type ErrorStateOptions struct {
	// Title heads it; "Something went wrong" when empty.
	Title string
	// Retry labels the button; "Retry" when empty.
	Retry string
}

var shake = []ui.Keyframe{
	{Value: 0}, {At: 70 * time.Millisecond, Value: -6}, {At: 140 * time.Millisecond, Value: 6},
	{At: 210 * time.Millisecond, Value: -4}, {At: 280 * time.Millisecond, Value: 4}, {At: 350 * time.Millisecond, Value: 0},
}

// ErrorState is a shaking error icon, message and Retry.
func ErrorState(message string, o ErrorStateOptions) (root, retry ui.Element) {
	if o.Title == "" {
		o.Title = "Something went wrong"
	}
	if o.Retry == "" {
		o.Retry = "Retry"
	}
	announced := ui.NewSignal(false)
	root, retry = state(icon.Must("circle-alert"), s.Palette.Danger, o.Title, message, o.Retry, false, func(i ui.Element) {
		anim := ui.Keyframes(shake)
		i.Style(s.X(func() float32 { return anim.Get() }))
	})
	if !announced.Get() {
		announced.Set(true)
		sound.Play(sound.Error)
		kit.Log("ErrorState", "shown")
	}
	kit.Click(retry, sound.Tap, func() {
		kit.Log("ErrorState", "retry")
	})
	return root, retry
}
