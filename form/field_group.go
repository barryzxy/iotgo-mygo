package form

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldGroupOptions tune a FieldGroup.
type FieldGroupOptions struct {
	// Help and Error are caller copy; errors mark controls invalid.
	Help, Error string
}

// FieldGroup labels a control; its error shakes in.
func FieldGroup(label string, o FieldGroupOptions, control func()) ui.Element {
	c := ui.Current()
	if label == "" || control == nil {
		panic("form: FieldGroup needs a label and a control")
	}
	t := c.Theme()
	f := ui.Field(label, control).Style(s.Width(s.Fill)).Description(o.Help).Error(o.Error)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.NewSignal[string]("")
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	run := ui.NewSignal(0)
	if o.Error != last.Peek() {
		if last.Set(o.Error); o.Error != "" {
			(*run)++
		}
	}
	if *run > 0 {
		d := t.Space(1)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		f.Style(s.Translate(f.Keyframes("shake", []ui.Keyframe{{Value: 0}, {At: 50 * time.Millisecond, Value: -d},
			{At: 100 * time.Millisecond, Value: d}, {At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Run: *run}), 0))
	}
	return f
}
