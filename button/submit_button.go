package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SubmitState is a SubmitButton's current phase.
type SubmitState int

const (
	SubmitIdle SubmitState = iota
	SubmitLoading
	SubmitSuccess
	SubmitError
)

// SubmitButton morphs through idle, loading, success and error.
func SubmitButton(label string, state func() SubmitState) ui.Element {
	if state == nil {
		state = func() SubmitState { return SubmitIdle }
	}
	prev := ui.NewSignal(state())

	ui.Effect(func() {
		cur := state()
		if cur != prev.Get() {
			switch cur {
			case SubmitSuccess:
				sound.Play(sound.Success)
			case SubmitError:
				sound.Play(sound.Error)
			case SubmitIdle, SubmitLoading:
			default:
				panic("button: unknown SubmitState")
			}
			prev.Set(cur)
		}
	})
	root := textBase(label).Disabled(func() bool { return state() == SubmitLoading }).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Show(func() bool { return state() == SubmitLoading }, func() {
			spin := ui.Loop(time.Second, ui.Linear)
			ui.Icon(icon.Must("loader-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return spin.Get() * 360 }))
		})
		ui.Show(func() bool { return state() != SubmitLoading }, func() {
			name := "arrow-up"
			switch state() {
			case SubmitIdle:
				name = "arrow-up"
			case SubmitSuccess:
				name = "check"
			case SubmitError:
				name = "x"
			default:
				panic("button: unknown SubmitState")
			}
			ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
	return root
}
