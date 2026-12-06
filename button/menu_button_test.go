package button

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMenuButton(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		MenuButton(c, "Sort", func(m *ui.Menu) {
			if m.Item("Name").Chosen() {
				picked = "Name"
			}
		})
	}, 300, 200)
	if !tt.HasText("Sort") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("Sort"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if picked != "" && picked != "Name" {
		t.Fatalf("picked %q", picked)
	}
	panics(t, "no label", func() {
		ui.Render(func(c *ui.Context) { MenuButton(c, "", func(m *ui.Menu) {}) }, 300, 200, 1)
	})
	panics(t, "no build", func() {
		ui.Render(func(c *ui.Context) { MenuButton(c, "Sort", nil) }, 300, 200, 1)
	})
}
