package form

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutosaveFormOptions tune an AutosaveForm.
type AutosaveFormOptions struct {
	// Delay is the pause before saving; one second when zero.
	Delay time.Duration
	// Saving and Saved are status copy.
	Saving, Saved string
}

// AutosaveForm reports Changed a pause after content bumps *edits.
func AutosaveForm(edits *uint64, o AutosaveFormOptions, content func()) ui.Element {
	c := ui.Current()
	if edits == nil || content == nil || o.Delay < 0 {
		panic(fmt.Sprintf("form: AutosaveForm needs edits, content and a delay of 0 or more, not %v", o.Delay))
	}
	if o.Delay == 0 {
		o.Delay = time.Second
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	seen := ui.Local(root, "seen", func() uint64 { return *edits })
	last := ui.Local(root, "last", func() time.Time { return time.Time{} })
	saving := ui.Local(root, "saving", func() bool { return false })
	return root.Children(func() {
		content()
		now := c.Now()
		if *edits != *seen {
			*seen, *last, *saving = *edits, now, true
		}
		if *saving {
			if left := o.Delay - now.Sub(*last); left > 0 {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(left)
			} else {
				*saving = false
				root.SetChanged()
				kit.Log("AutosaveForm", "saved", "edits", *edits)
			}
		}
		// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
		if !last.IsZero() {
			feedback.SaveStatus(*saving, feedback.SaveStatusOptions{Saving: o.Saving, Saved: o.Saved})
		}
	})
}
