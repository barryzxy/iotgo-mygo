package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// panel boxes a floating control with the shared card skin, so every
// overlay reads as one family instead of four unrelated popups.
func panel(w float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(s.Width(w), s.Gap(t.Space(0.5)), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.20)}))
}

// poke notifies the host of a control edit and builds the editor again. It
// only closes over the shared state, never over a canvas element handle, which
// is the difference between a safe overlay and the crash we already fixed.
func poke(st *editState, change func()) {
	if change != nil {
		change()
	}
	st.changed()
}

// chime sounds a floating panel as it comes up and as it folds away, however
// the host cleared the flag. The controls over a canvas are built again with
// every edit, and a watcher made anew only ever compares against the value it
// was made under, so the memory of the last state is handed in from outside:
// for the editor's panels it lives in the state, which outlives any one panel.
func chime(was *bool, show *ui.Signal[bool]) {
	ui.Effect(func() {
		up := show.Get()
		if up == *was {
			return
		}
		*was = up
		if up {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	})
}

// pressFace shrinks a control while it is held, the way kit.Press does.
// flow sits in kit's own tier, so the layering check forbids the import;
// the pose is copied here rather than the feedback left out.
func pressFace(e ui.Element) ui.Element {
	return e.Style(s.Pressed(s.Scale(0.97)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}))
}
