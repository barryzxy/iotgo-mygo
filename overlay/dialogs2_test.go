package overlay

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShortcutSheet(t *testing.T) {
	groups := []ShortcutGroup{{"Edit", []Shortcut{{"Copy", []string{"Ctrl", "C"}}}}, {"View", []Shortcut{{"Zoom in", []string{"Ctrl", "+"}}}}}
	open, changed := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		ShortcutSheet("Shortcuts", groups, &open, ShortcutSheetOptions{}).OnChange(func() { changed++ })
	}, 700, 500)
	before := baseline()
	open = true
	tt.Frame()
	settles(t, tt, "sheet")
	if !tt.HasText("Zoom in") || !tt.HasText("Ctrl") {
		t.Fatalf("sheet %q", tt.Texts())
	}
	click(t, tt, "Close")
	if open || changed != 1 {
		t.Errorf("close: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Open, sound.Close)
	panics(t, "no keys", func() {
		render(func() {
			o := true
			ShortcutSheet("x", []ShortcutGroup{{"A", []Shortcut{{"Copy", nil}}}}, &o, ShortcutSheetOptions{})
		})
	})
}

func TestStepDialog(t *testing.T) {
	step, open, changed := 0, true, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		StepDialog("Checkout", []string{"Name", "Plan", "Pay"}, &step, &open, func(i int) { ui.Text(fmt.Sprint("Page ", i)) },
			StepDialogOptions{Count: "Paso %d de %d"}).OnChange(func() { changed++ })
	}, 600, 500)
	settles(t, tt, "dialog")
	if !tt.HasText("Paso 1 de 3") || !tt.HasText("Page 0") {
		t.Fatalf("first step %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Back")
	click(t, tt, "Next")
	if step != 1 || !tt.FrameRequested() {
		t.Fatalf("Next: step %d, sliding %v", step, tt.FrameRequested())
	}
	settles(t, tt, "slide")
	click(t, tt, "Next")
	settles(t, tt, "last")
	click(t, tt, "Done")
	if open || changed != 3 {
		t.Errorf("Done: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
}

func TestRenameDialog(t *testing.T) {
	name, open, changed := "report.pdf", false, 0
	tt := ui.NewTester(func() {
		root, _ := RenameDialog("Rename file", &name, &open, RenameDialogOptions{})
		root.OnChange(func() { changed++ })
	}, 600, 400)
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !open || name != "report.pdf" {
		t.Fatalf("unchanged Enter: open %v, name %q", open, name)
	}
	before := baseline()
	tt.Type("notes")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if name != "notes.pdf" || open || changed != 1 {
		t.Errorf("rename: name %q, open %v, changed %d", name, open, changed)
	}
	cues(t, before, sound.Success)
}

func TestSessionTimeout(t *testing.T) {
	deadline, open, stays, changed := time.Now().Add(5*time.Second), true, 0, 0
	before := baseline()
	tt := ui.NewTester(func() {
		root, stay, _ := SessionTimeout(deadline, &open, SessionTimeoutOptions{})
		stay.OnClick(func() { stays++ })
		root.OnChange(func() { changed++ })
	}, 600, 400)
	if !tt.HasText("You will be signed out in 5 s.") {
		t.Fatalf("start %q", tt.Texts())
	}
	tt.Advance(1100 * time.Millisecond)
	if !tt.HasText("You will be signed out in 4 s.") {
		t.Fatalf("a second on %q", tt.Texts())
	}
	click(t, tt, "Stay signed in")
	if open || stays != 1 {
		t.Fatalf("stay: open %v, stays %d", open, stays)
	}
	cues(t, before, sound.Warning, sound.Tap)
	deadline, open = time.Now().Add(2*time.Second), true
	tt.Frame()
	tt.Advance(3 * time.Second)
	if open || changed != 2 {
		t.Errorf("expiry: open %v, changed %d", open, changed)
	}
	panics(t, "no deadline", func() {
		render(func() { o := true; SessionTimeout(time.Time{}, &o, SessionTimeoutOptions{}) })
	})
}

func TestFeedbackWidget(t *testing.T) {
	text, open, sent := "", false, 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			_, send := FeedbackWidget(&text, &open, FeedbackWidgetOptions{})
			send.OnClick(func() { sent++ })
		})
	}, 600, 500)
	before := baseline()
	click(t, tt, "Feedback")
	settles(t, tt, "form")
	tt.Type("Great")
	tt.Frame()
	click(t, tt, "Send")
	if text != "Great" || sent != 1 || open {
		t.Fatalf("send: text %q, sent %d, open %v", text, sent, open)
	}
	cues(t, before, sound.Open, sound.Send)
	text, open = "  ", true
	tt.Frame()
	settles(t, tt, "reopened")
	click(t, tt, "Send")
	if sent != 1 || !open {
		t.Errorf("blank send: sent %d, open %v", sent, open)
	}
}

func TestAskReportsCloses(t *testing.T) {
	for _, rename := range []bool{false, true} {
		value, open, changed := "report.pdf", false, 0
		tt := ui.NewTester(func() {
			var root ui.Element
			if rename {
				root, _ = RenameDialog("Rename file", &value, &open, RenameDialogOptions{})
			} else {
				root, _ = PromptDialog("Rename file", &value, &open, PromptDialogOptions{})
			}
			root.OnChange(func() { changed++ })
		}, 600, 400)
		closes := []func(){
			func() { click(t, tt, "Cancel") },
			func() { tt.Key(0, ui.KeyEscape); tt.Frame() },
			func() { tt.ClickAt(ui.Point{X: 5, Y: 5}); tt.Frame() },
		}
		for i, shut := range closes {
			open = true
			tt.Frame()
			settles(t, tt, "dialog")
			shut()
			if open || changed != i+1 || value != "report.pdf" {
				t.Errorf("rename %v, close %d: open %v, changed %d, value %q", rename, i, open, changed, value)
			}
		}
	}
}
