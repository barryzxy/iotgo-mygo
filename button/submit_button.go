package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SubmitState is a SubmitButton's current phase.
type SubmitState int

// Submit phases.
const (
	SubmitIdle SubmitState = iota
	SubmitLoading
	SubmitSuccess
	SubmitError
)

// SubmitButton morphs through idle, loading, success and error.
func SubmitButton(label string, state SubmitState) ui.Element {
	if state < SubmitIdle || state > SubmitError {
		panic("button: SubmitButton state out of range")
	}

	root := textBase(label).Disabled(state == SubmitLoading).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	previous := ui.Local(root, "previous", func() SubmitState { return state })
	if state != *previous {
		if state == SubmitSuccess {
			sound.Play(sound.Success)
		} else if state == SubmitError {
			sound.Play(sound.Error)
		}
		*previous = state
	}
	root.Children(func() {
		name := "arrow-up"
		switch state {
		case SubmitLoading:
			name = "loader-circle"
		case SubmitSuccess:
			name = "check"
		case SubmitError:
			name = "x"
		}
		glyph := ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		if state == SubmitLoading {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			glyph.Style(s.Rotate(glyph.Loop("spin", time.Second, ui.Linear) * 360))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
	return root
}
