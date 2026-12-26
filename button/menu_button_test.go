package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestMenuButton(t *testing.T) {
	picked := ""
	tt := uitest.Open(t, func() {
		MenuButton("Sort", func(m *ui.Menu) {
			m.Item("Name").OnClick(func() {
				picked = "Name"
			})
		})
	}, 300, 200)
	if !tt.HasText("Sort") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("Sort"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Name"); err != nil {
		t.Fatal(err)
	}
	if picked != "Name" {
		t.Fatalf("picked %q", picked)
	}
	panics(t, "no label", func() {
		ui.Render(func() { MenuButton("", func(m *ui.Menu) {}) }, 300, 200, 1)
	})
	panics(t, "no build", func() {
		ui.Render(func() { MenuButton("Sort", nil) }, 300, 200, 1)
	})
	quiet(t, tt)
}
