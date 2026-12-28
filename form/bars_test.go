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
	dirty := ui.NewSignal(false)
	before := baseline()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(300)).Children(func() {
			// The bar reads the flag on every build, so the view is made once
			// and follows the signal rather than being rebuilt for it.
			ActionBar(dirty.Get, ActionBarOptions{}, func() { ui.Text("content") })
		})
	}, 400, 300)
	settles(t, tt, "ActionBar hidden")
	find(t, tt, "content")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	cues(t, before)
	dirty.Set(true)
	tt.Frame()
	if !tt.FrameRequested() && !tt.Animating() {
		t.Error("bar did not slide")
	}
	settles(t, tt, "ActionBar shown")
	click(t, tt, "Save")
	click(t, tt, "Cancel")
	cues(t, before, sound.Success, sound.Tap)
}

func TestDirtyBar(t *testing.T) {
	dirty := ui.NewSignal(true)
	before := baseline()
	tt := ui.NewTester(func() {
		DirtyBar(dirty.Get, DirtyBarOptions{})
	}, 400, 120)
	settles(t, tt, "DirtyBar")
	find(t, tt, "Unsaved changes")
	click(t, tt, "Discard")
	click(t, tt, "Save")
	dirty.Set(false)
	tt.Frame()
	settles(t, tt, "DirtyBar hidden")
	if err := tt.Click("Save"); err == nil {
		t.Fatal("hidden bar's Save took a click")
	}
	cues(t, before, sound.Close, sound.Success)
}

// OnSave/OnDiscard 是宿主的手：提示音与日志仍归这一横，回调只是搭在同一击上——
// 在返回的按钮上再挂一次 OnClick 会把它们顶掉（OnClick 是覆盖不是叠加）。
func TestDirtyBarHands(t *testing.T) {
	dirty := ui.NewSignal(true)
	saved, reverted := 0, 0
	before := baseline()
	tt := ui.NewTester(func() {
		DirtyBar(dirty.Get, DirtyBarOptions{OnSave: func() { saved++ }, OnDiscard: func() { reverted++ }})
	}, 400, 120)
	settles(t, tt, "DirtyBar hands")
	click(t, tt, "Save")
	click(t, tt, "Discard")
	if saved != 1 || reverted != 1 {
		t.Errorf("saved = %d, reverted = %d，想要各 1", saved, reverted)
	}
	cues(t, before, sound.Success, sound.Close)
}

func TestErrorSummary(t *testing.T) {
	a, b := ui.NewSignal(""), ui.NewSignal("")
	shown := ui.NewSignal(false)
	var name, email ui.Element
	before := baseline()
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			// The summary takes the fields it points at, so it is made once
			// they are, when the caller says there are errors to report.
			ui.Show(func() bool { return shown.Get() }, func() {
				ErrorSummary([]feedback.FormError{
					{Message: "Name is required", Field: name},
					{Message: "Email is invalid", Field: email},
				}, ErrorSummaryOptions{})
			})
			name = ui.TextInput(a).Key("name").Label("Name")
			email = ui.TextInput(b).Key("email").Label("Email")
		})
	}, 400, 400)
	if tt.HasText("Fix 2 problems") {
		t.Error("summary shown without errors")
	}
	cues(t, before)
	shown.Set(true)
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
	settles(t, tt, "RequiredLegend")
	find(t, tt, "Needed")
	find(t, tt, "*")
}

func TestAutosaveForm(t *testing.T) {
	text := ui.NewSignal("")
	var edits uint64
	saves := 0
	// The pause ends in a save the caller hears about: with the view made
	// once, the count shows the form saved rather than a poll of the root.
	tt := ui.NewTester(func() {
		AutosaveForm(&edits, AutosaveFormOptions{OnSave: func() { saves++ }}, func() {
			ui.TextInput(text).Label("Note").OnChange(func() { edits++ })
		})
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
