package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccordion(t *testing.T) {
	opens := []bool{true, false}
	changed := 0
	tt := ui.NewTester(func() {
		c := ui.Current()
		Accordion(func() {
			for i, title := range []string{"First", "Second"} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if AccordionItem(title, &opens[i], func() { ui.Text("Body " + title) }).Changed() {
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
		ui.Render(func() { AccordionItem("x", nil, func() {}) }, 300, 200, 1)
	})
}
