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
	last := ui.NewSignal[string]("")
	run := ui.NewSignal(0)
	if o.Error != last.Peek() {
		if last.Set(o.Error); o.Error != "" {
			(*run)++
		}
	}
	if *run > 0 {
		d := t.Space(1)
		f.Style(s.Translate(f.Keyframes("shake", []ui.Keyframe{{Value: 0}, {At: 50 * time.Millisecond, Value: -d},
			{At: 100 * time.Millisecond, Value: d}, {At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Run: *run}), 0))
	}
	return f
}
