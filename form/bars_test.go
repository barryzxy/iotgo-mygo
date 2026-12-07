package form

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestActionBar(t *testing.T) {
	dirty := false
	saved, cancelled := 0, 0
	tt := ui.NewTester(func() {
		ui.Column().Size(400, 300).Children(func() {
			_, save, cancel := ActionBar(dirty, ActionBarOptions{}, func() { ui.Text("content") })
			if save.Clicked() {
				saved++
			}
			if cancel.Clicked() {
				cancelled++
			}
		})
	}, 400, 300)
	settles(t, tt, "ActionBar hidden")
	find(t, tt, "content")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	if saved != 0 {
		t.Fatal("hidden bar saved")
	}
	dirty = true
	tt.Frame()
	if !tt.FramePending() {
		t.Error("bar did not slide")
	}
	settles(t, tt, "ActionBar shown")
	before := baseline()
	click(t, tt, "Save")
	click(t, tt, "Cancel")
	if saved != 1 || cancelled != 1 {
		t.Errorf("saved %d, cancelled %d", saved, cancelled)
	}
	cues(t, before, sound.Success, sound.Tap)
}

func TestDirtyBar(t *testing.T) {
	dirty := true
	discarded, saved := 0, 0
	before := baseline()
	tt := ui.NewTester(func() {
		_, discard, save := DirtyBar(dirty, DirtyBarOptions{})
		if discard.Clicked() {
			discarded++
		}
		if save.Clicked() {
			saved++
		}
	}, 400, 120)
	settles(t, tt, "DirtyBar")
	find(t, tt, "Unsaved changes")
	click(t, tt, "Discard")
	click(t, tt, "Save")
	dirty = false
	tt.Frame()
	settles(t, tt, "DirtyBar hidden")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	if discarded != 1 || saved != 1 {
		t.Errorf("discarded %d, saved %d", discarded, saved)
	}
	cues(t, before, sound.Close, sound.Success)
}

func TestErrorSummary(t *testing.T) {
	// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
	var name, email ui.Handle
	a, b := "", ""
	var errs []feedback.FormError
	before := baseline()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ErrorSummary(errs, ErrorSummaryOptions{})
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a in a *ui.Signal and pass it
			// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
			ui.TextInput(&a).Key("name").Label("Name").Bind(&name)
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep b in a *ui.Signal and pass it
			ui.TextInput(&b).Key("email").Label("Email").Bind(&email)
		})
	}, 400, 400)
	if tt.HasText("Fix 0 problems") {
		t.Error("summary shown without errors")
	}
	cues(t, before)
	errs = []feedback.FormError{{Message: "Name is required", Field: &name}, {Message: "Email is invalid", Field: &email}}
	tt.Frame()
	settles(t, tt, "ErrorSummary")
	find(t, tt, "Fix 2 problems")
	click(t, tt, "Email is invalid")
	if !tt.Focused("Email") {
		t.Error("click did not focus the field")
	}
	cues(t, before, sound.Error, sound.Tap)
}

func TestHelpPopover(t *testing.T) {
	before := baseline()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() { HelpPopover("About the slug", "The slug is the last part of the link.") })
	}, 400, 300)
	click(t, tt, "About the slug")
	settles(t, tt, "HelpPopover")
	find(t, tt, "The slug is the last part of the link.")
	tt.Key(0, ui.KeyEscape)
	settles(t, tt, "HelpPopover closed")
	if tt.HasText("The slug is the last part of the link.") {
		t.Error("Escape left it open")
	}
	click(t, tt, "About the slug")
	settles(t, tt, "HelpPopover again")
	find(t, tt, "The slug is the last part of the link.")
	cues(t, before, sound.Open, sound.Open)
	panics(t, "no help", func() { render(func() { HelpPopover("A", "") }) })
}

func TestRequiredLegend(t *testing.T) {
	tt := ui.NewTester(func() { RequiredLegend(RequiredLegendOptions{Text: "Needed"}) }, 300, 60)
	if !tt.FramePending() {
		t.Error("legend did not fade in")
	}
	settles(t, tt, "RequiredLegend")
	find(t, tt, "Needed")
	find(t, tt, "*")
}

func TestAutosaveForm(t *testing.T) {
	var text string
	var edits uint64
	saves := 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if AutosaveForm(&edits, AutosaveFormOptions{}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep text in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if ui.TextInput(&text).Label("Note").Changed() {
				edits++
			}
		}).Changed() {
			saves++
		}
	}, 400, 200)
	if tt.HasText("Saved") || tt.HasText("Saving…") {
		t.Error("status shown before any edit")
	}
	typeInto(t, tt, "Note", "hi")
	tt.Advance(500 * time.Millisecond)
	typeInto(t, tt, "Note", "!")
	tt.Advance(700 * time.Millisecond)
	if saves != 0 {
		t.Fatal("saved before the pause ended")
	}
	tt.Advance(time.Second)
	settles(t, tt, "AutosaveForm")
	if saves != 1 {
		t.Errorf("saved %d times, want once", saves)
	}
	panics(t, "negative delay", func() {
		render(func() { AutosaveForm(&edits, AutosaveFormOptions{Delay: -1}, func() {}) })
	})
}
