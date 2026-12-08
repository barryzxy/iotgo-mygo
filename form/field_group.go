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
	t := ui.Untrack(c.Theme)
	f := ui.Field(label, control).Style(s.Width(s.Fill)).Description(o.Help).Error(o.Error)
	// An error shakes as it shows, and the caller shows one by building the
	// group with it: the keyframes play from their first frame on assembly.
	if o.Error != "" {
		d := t.Space(1)
		shake := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 50 * time.Millisecond, Value: -d},
			{At: 100 * time.Millisecond, Value: d}, {At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
		f.Style(s.X(shake.Get))
	}
	return f.Element
}
