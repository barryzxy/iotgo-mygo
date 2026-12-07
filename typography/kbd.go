package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var keyPressFrames = []ui.Keyframe{
	{Value: 0},
	{At: 60 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
}

// keyCap draws one cap and replays its press.
func keyCap(label string, run uint64, delay time.Duration) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	cap := ui.Row().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
		Border), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.BorderWidth(1, 1, 2, 1))
	if run > 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		p := cap.Keyframes("press", keyPressFrames, ui.KeyframeOptions{Run: run, Delay: delay})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		cap.Style(s.Translate(0, 2*p))
	}
	return cap.Children(func() { ui.Text(label) })
}

// pressRun advances when pressed rises.
func pressRun(e ui.Element, pressed bool) uint64 {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	run := ui.Local(e, "run", func() uint64 { return 0 })
	was := ui.Local(e, "pressed", func() bool { return false })
	if pressed && !*was {
		(*run)++
	}
	*was = pressed
	return *run
}

// Kbd is a key cap pressing on caller matches.
func Kbd(label string, pressed bool) ui.Element {
	root := ui.Box()
	run := pressRun(root, pressed)
	return root.Children(func() { keyCap(label, run, 0) })
}
