package button

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPopoverMenuButton(t *testing.T) {
	picked := ""
	tt := uitest.Open(t, func() {
		PopoverMenuButton("More", func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() {
				picked = "Rename"
			})
		}, PopoverMenuButtonOptions{})
	}, 300, 200)
	if !tt.HasText("More") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	if picked != "Rename" {
		t.Fatalf("picked %q", picked)
	}
	panics(t, "no label", func() {
		ui.Render(func() {
			PopoverMenuButton("", func(m *ui.Menu) {}, PopoverMenuButtonOptions{})
		}, 300, 200, 1)
	})
	panics(t, "no build", func() {
		ui.Render(func() {
			PopoverMenuButton("More", nil, PopoverMenuButtonOptions{})
		}, 300, 200, 1)
	})
	quiet(t, tt)
}

func TestPopoverMenuButtonAnchors(t *testing.T) {
	tt := uitest.Open(t, func() {
		PopoverMenuButton("Side", func(m *ui.Menu) {
			m.Item("Next")
		}, PopoverMenuButtonOptions{Placement: ui.Placement{Side: ui.SideTop, Align: s.End}})
	}, 300, 200)
	tt.Frame()
	if !tt.HasText("Side") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	quiet(t, tt)
}
