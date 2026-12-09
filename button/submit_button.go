package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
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
	// The chime of a submit is an edge: a watch says where the state went,
	// so the button needs no signal to remember it in. The name is checked
	// where the state is read, which is the frame the app first hands over a
	// value the button cannot show.
	//
	// kit.WhenMoved rather than ui.Watch: a watch applies once on the pass
	// that assembled the button, and the state it was made under is not a
	// change to announce. The old hand-rolled flag did the same job, but it
	// was one more local to remember; WhenMoved compares against the last
	// pass, so a host that rebuilds the page stays silent too.
	kit.WhenMoved(func() SubmitState {
		cur := state()
		switch cur {
		case SubmitIdle, SubmitLoading, SubmitSuccess, SubmitError:
		default:
			panic("button: unknown SubmitState")
		}
		return cur
	}, func(cur, _ SubmitState) {
		switch cur {
		case SubmitSuccess:
			sound.Play(sound.Success)
		case SubmitError:
			sound.Play(sound.Error)
		}
	})
	root := textBase(label).Disabled(func() bool { return state() == SubmitLoading }).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Show(func() bool { return state() == SubmitLoading }, func() {
			spin := ui.Loop(time.Second, ui.Linear)
			ui.Icon(icon.Must("loader-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return spin.Get() * 360 }))
		})
		ui.Show(func() bool { return state() != SubmitLoading }, func() {
			// The arrow is a function: worked out as it is drawn, the icon
			// turns with the state, which a name settled while the branch was
			// built would never do.
			ui.Icon(func() *ui.SVG {
				switch state() {
				case SubmitIdle, SubmitLoading:
					// Loading hides this arrow, but a frame may still ask for
					// it while the branch folds away, so it answers with the
					// idle arrow rather than a panic.
					return icon.Must("arrow-up")
				case SubmitSuccess:
					return icon.Must("check")
				case SubmitError:
					return icon.Must("x")
				default:
					panic("button: unknown SubmitState")
				}
			}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
	return root
}
