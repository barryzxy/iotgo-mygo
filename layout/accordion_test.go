package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestAccordion(t *testing.T) {
	opens := []bool{true, false}
	changed := 0
	tt := uitest.Open(t, func() {
		Accordion(func() {
			for i, title := range []string{"First", "Second"} {
				AccordionItem(title, &opens[i], func() { ui.Text("Body " + title) }).Key(i).
					OnChange(func() { changed++ })
			}
		})
	}, 400, 300)
	if !tt.HasText("Body First") || tt.HasText("Body Second") {
		t.Fatalf("initial: %q", tt.Texts())
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "accordion open")
	if !opens[1] || changed != 1 || !tt.HasText("Body Second") {
		t.Fatalf("click: open %v, changed %d, %q", opens[1], changed, tt.Texts())
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "accordion close")
	if opens[0] || changed != 2 || !tt.HasText("Body Second") {
		t.Fatalf("close: open %v, changed %d", opens[0], changed)
	}
	panics(t, "no open", func() {
		ui.Render(func() { AccordionItem("x", nil, func() {}) }, 300, 200, 1)
	})
	quiet(t, tt)
}
