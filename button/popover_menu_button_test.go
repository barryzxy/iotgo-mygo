package button

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPopoverMenuButton(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		PopoverMenuButton(c, "More", func(m *ui.Menu) {
			if m.Item("Rename").Chosen() {
				picked = "Rename"
			}
		}, PopoverMenuButtonOptions{})
	}, 300, 200)
	if !tt.HasText("More") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if picked != "" && picked != "Rename" {
		t.Fatalf("picked %q", picked)
	}
	panics(t, "no label", func() {
		ui.Render(func(c *ui.Context) {
			PopoverMenuButton(c, "", func(m *ui.Menu) {}, PopoverMenuButtonOptions{})
		}, 300, 200, 1)
	})
	panics(t, "no build", func() {
		ui.Render(func(c *ui.Context) {
			PopoverMenuButton(c, "More", nil, PopoverMenuButtonOptions{})
		}, 300, 200, 1)
	})
}

func TestPopoverMenuButtonAnchors(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		PopoverMenuButton(c, "Side", func(m *ui.Menu) {
			m.Item("Next")
		}, PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
	}, 300, 200)
	tt.Frame()
	if !tt.HasText("Side") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
}
