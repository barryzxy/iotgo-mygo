package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// formatTrigger 是调用方自己构建的触发钮，带着一块看得见的可点区域。
func formatTrigger() ui.Element {
	return ui.ButtonBase().Label("Format").Style(style.Width(100), style.Height(32)).Children(func() {
		ui.Text("Format")
	})
}

// TestAnchorMenu 驱动一颗调用方构建的触发钮，列出分组并让选中播一声提示。
func TestAnchorMenu(t *testing.T) {
	list := []MenuItem{
		{Label: "Bold", Icon: "bold", Group: "Text"},
		{Label: "Italic", Icon: "italic", Group: "Text"},
		{Label: "Export", Icon: "download", Group: "File"},
	}
	chosen, open := -1, false
	tt := newView(t, func() {
		AnchorMenu(formatTrigger(), "Format", list, &chosen, &open)
	}, 500, 400)
	if tt.HasText("Bold") {
		t.Fatalf("menu opened on its own: %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Format")
	settles(t, tt, "anchor menu")
	if !open || !tt.HasText("Bold") || !tt.HasText("Text") || !tt.HasText("File") {
		t.Fatalf("grouped list %q", tt.Texts())
	}
	click(t, tt, "Export")
	tt.Frame()
	if chosen != 2 || open {
		t.Errorf("choice %d, open %v", chosen, open)
	}
	cues(t, before, sound.Open, sound.Select)
}

// TestAnchorMenuChecks 盖的是宿主必须遵守的那份 panic 契约。
func TestAnchorMenuChecks(t *testing.T) {
	open, chosen := false, -1
	panics(t, "no items", func() {
		render(func() {
			AnchorMenu(formatTrigger(), "Format", nil, &chosen, &open)
		})
	})
	panics(t, "no open", func() {
		render(func() {
			AnchorMenu(formatTrigger(), "Format", []MenuItem{{Label: "Bold"}}, &chosen, nil)
		})
	})
	panics(t, "no label", func() {
		render(func() {
			AnchorMenu(formatTrigger(), "", []MenuItem{{Label: "Bold"}}, &chosen, &open)
		})
	})
	stale := 4
	panics(t, "stale choice", func() {
		render(func() {
			AnchorMenu(formatTrigger(), "Format", []MenuItem{{Label: "Bold"}}, &stale, &open)
		})
	})
}
