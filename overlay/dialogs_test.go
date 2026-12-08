package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestModal(t *testing.T) {
	open, changed := false, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		Modal("Settings", &open, ModalOptions{}, func() { ui.Text("Body") }).OnChange(func() { changed++ })
	}, 600, 400)
	before := baseline()
	open = true
	tt.Frame()
	if !tt.HasText("Body") || !tt.FrameRequested() {
		t.Fatalf("did not scale in: %q", tt.Texts())
	}
	settles(t, tt, "Modal")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || changed != 1 || tt.HasText("Body") {
		t.Fatalf("Escape: open %v, changed %d", open, changed)
	}
	open = true
	tt.Frame()
	click(t, tt, "Close")
	if open || changed != 2 {
		t.Errorf("close button: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Open, sound.Close, sound.Open, sound.Close)
	panics(t, "no content", func() { render(func() { o := true; Modal("x", &o, ModalOptions{}, nil) }) })
}

func TestConfirmAndDangerDialogs(t *testing.T) {
	open, yes, changed := true, 0, 0
	tt := ui.NewTester(func() {
		// 动作从选项进来：1.0 的 OnClick 只有一个槽位，宿主再往返回的按钮上挂
		// 一个，组件自己那下收起就没了。
		root, _ := ConfirmDialog("Publish?", "Everyone will see it.", &open, ConfirmDialogOptions{
			Confirmed: func() { yes++ },
		})
		root.OnChange(func() { changed++ })
	}, 600, 400)
	click(t, tt, "Confirm")
	if open || yes != 1 {
		t.Fatalf("confirm: open %v, confirmed %d", open, yes)
	}
	before := baseline()
	open = true
	tt.Frame()
	click(t, tt, "Cancel")
	if open || yes != 1 || changed != 1 {
		t.Errorf("cancel: open %v, confirmed %d, changed %d", open, yes, changed)
	}
	cues(t, before, sound.Open, sound.Tap)
	// The dim press and the key are the dismissal no button sounds for:
	// the base says the panel came down without choosing anything.
	open = true
	tt.Frame()
	before = baseline()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open {
		t.Fatal("Escape left the dialog up")
	}
	cues(t, before, sound.Close)

	open, yes = false, 0
	td := ui.NewTester(func() {
		DangerDialog("Delete project?", "This cannot be undone.", &open, DangerDialogOptions{
			Confirmed: func() { yes++ },
		})
	}, 600, 400)
	before = baseline()
	open = true
	td.Frame()
	click(t, td, "Delete")
	if open || yes != 1 {
		t.Errorf("danger: open %v, confirmed %d", open, yes)
	}
	cues(t, before, sound.Warning, sound.Delete)
}

func TestPromptDialog(t *testing.T) {
	value, open, changed := "old", false, 0
	tt := ui.NewTester(func() {
		root, _ := PromptDialog("Rename", &value, &open, PromptDialogOptions{})
		root.OnChange(func() { changed++ })
	}, 600, 400)
	open = true
	tt.Frame()
	before := baseline()
	tt.Command("selectAll")
	tt.Type("Ada")
	tt.Frame()
	if value != "old" || changed != 0 {
		t.Fatalf("typing reached the value: %q, changed %d", value, changed)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != "Ada" || open || changed != 1 {
		t.Fatalf("Enter: value %q, open %v, changed %d", value, open, changed)
	}
	cues(t, before, sound.Success)
	open = true
	tt.Frame()
	tt.Command("selectAll")
	tt.Type(" ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !open || value != "Ada" {
		t.Errorf("blank submitted: open %v, value %q", open, value)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || value != "Ada" || changed != 2 {
		t.Errorf("Escape: open %v, value %q, changed %d", open, value, changed)
	}
}

func TestFullscreenModal(t *testing.T) {
	open := false
	tt := ui.NewTester(func() {
		FullscreenModal("Editor", &open, FullscreenModalOptions{}, func() { ui.Text("Canvas") })
	}, 600, 400)
	before := baseline()
	open = true
	tt.Frame()
	if !tt.HasText("Canvas") || !tt.FrameRequested() {
		t.Fatalf("did not slide up: %q", tt.Texts())
	}
	settles(t, tt, "FullscreenModal")
	if r := find(t, tt, "Editor"); r.W < 500 {
		t.Errorf("does not fill the window: %+v", r)
	}
	click(t, tt, "Close")
	if open {
		t.Error("still open")
	}
	cues(t, before, sound.Open)
}

func TestWhatsNew(t *testing.T) {
	page, open, changed := 0, true, 0
	fs := []Feature{{"sparkles", "Themes", "Pick a look."}, {"zap", "Speed", "Twice as fast."}, {"bell", "Alerts", "Hear about it."}}
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		WhatsNew("What's new", fs, &page, &open, WhatsNewOptions{}).OnChange(func() { changed++ })
	}, 600, 400)
	before := baseline()
	click(t, tt, "Next")
	if page != 1 || !tt.FrameRequested() {
		t.Fatalf("page %d, sliding %v", page, tt.FrameRequested())
	}
	click(t, tt, "Back")
	click(t, tt, "Next")
	click(t, tt, "Next")
	if page != 2 || tt.HasText("Next") {
		t.Fatalf("last page %d, %q", page, tt.Texts())
	}
	click(t, tt, "Done")
	if open || changed != 5 {
		t.Errorf("done: open %v, changed %d", open, changed)
	}
	cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe, sound.Swipe, sound.Tap)
	panics(t, "page past the end", func() {
		render(func() { p, o := 3, true; WhatsNew("x", fs, &p, &o, WhatsNewOptions{}) })
	})
}
