package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccordion(t *testing.T) {
	opens := []bool{true, false}
	changed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		Accordion(c, func() {
			for i, title := range []string{"First", "Second"} {
				c.Key(i)
				if AccordionItem(c, title, &opens[i], func() { ui.Text(c, "Body "+title) }).Changed() {
					changed++
				}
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
		ui.Render(func(c *ui.Context) { AccordionItem(c, "x", nil, func() {}) }, 300, 200, 1)
	})
}
