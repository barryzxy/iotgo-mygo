package overlay

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// formatTrigger is a caller-built trigger with a visible area to click.
func formatTrigger(c *ui.Context) ui.Element {
	return ui.ButtonBase(c).Label("Format").Size(100, 32).Children(func() {
		ui.Text(c, "Format")
	})
}

// TestAnchorMenu drives a caller-built trigger, lists groups and cues a choice.
func TestAnchorMenu(t *testing.T) {
	list := []MenuItem{
		{Label: "Bold", Icon: "bold", Group: "Text"},
		{Label: "Italic", Icon: "italic", Group: "Text"},
		{Label: "Export", Icon: "download", Group: "File"},
	}
	chosen, open := -1, false
	tt := ui.NewTester(func(c *ui.Context) {
		AnchorMenu(c, formatTrigger(c), "Format", list, &chosen, &open)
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

// TestAnchorMenuChecks covers the panic contract hosts must respect.
func TestAnchorMenuChecks(t *testing.T) {
	open, chosen := false, -1
	panics(t, "no items", func() {
		render(func(c *ui.Context) {
			AnchorMenu(c, formatTrigger(c), "Format", nil, &chosen, &open)
		})
	})
	panics(t, "no open", func() {
		render(func(c *ui.Context) {
			AnchorMenu(c, formatTrigger(c), "Format", []MenuItem{{Label: "Bold"}}, &chosen, nil)
		})
	})
	panics(t, "no label", func() {
		render(func(c *ui.Context) {
			AnchorMenu(c, formatTrigger(c), "", []MenuItem{{Label: "Bold"}}, &chosen, &open)
		})
	})
	stale := 4
	panics(t, "stale choice", func() {
		render(func(c *ui.Context) {
			AnchorMenu(c, formatTrigger(c), "Format", []MenuItem{{Label: "Bold"}}, &stale, &open)
		})
	})
}
