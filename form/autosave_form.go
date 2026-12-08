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
	// OnSave runs when the pause ends and the form saves.
	OnSave func()
}

// AutosaveForm saves a pause after content bumps *edits.
func AutosaveForm(edits *uint64, o AutosaveFormOptions, content func()) ui.Element {
	c := ui.Current()
	if edits == nil || content == nil || o.Delay < 0 {
		panic(fmt.Sprintf("form: AutosaveForm needs edits, content and a delay of 0 or more, not %v", o.Delay))
	}
	if o.Delay == 0 {
		o.Delay = time.Second
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	seen := ptrValue(edits, "uint64")
	saving := ui.NewSignal(false)
	touched := ui.NewSignal(false)
	// Each edit puts the save off again, and only the last one to wait saves:
	// the counter tells a save whose pause was cut short to keep quiet.
	var last uint64
	var token int
	ui.Watch(seen.Get, func(v, _ uint64) {
		if v == last {
			return
		}
		last = v
		token++
		mine := token
		saving.Set(true)
		touched.Set(true)
		c.After(o.Delay, func() {
			if mine != token {
				return
			}
			saving.Set(false)
			kit.Log("AutosaveForm", "saved", "edits", v)
			if o.OnSave != nil {
				o.OnSave()
			}
		})
	})
	return root.Children(func() {
		content()
		// The status shows once something was edited, and stays on what it did.
		ui.Show(func() bool { return touched.Get() }, func() {
			feedback.SaveStatus(func() bool { return saving.Get() }, feedback.SaveStatusOptions{Saving: o.Saving, Saved: o.Saved})
		})
	})
}
