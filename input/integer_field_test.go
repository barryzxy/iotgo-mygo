package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestTextFieldBuffer(t *testing.T) {
	buf, edits := ui.NewTextBuffer(""), 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if TextField("Notes", nil, TextFieldOptions{Buffer: buf}).Changed() {
			edits++
		}
	}, 400, 240)
	before := baseline()
	r := find(t, tt, "Notes")
	tt.ClickAt(r.X+20, r.Y+r.H+20)
	tt.Type("draft")
	if buf.String() != "draft" || edits == 0 || !appended(before, sound.Tick) {
		t.Fatalf("buffer %q edits %d", buf.String(), edits)
	}
}

func TestTextFieldLeadsWithIcon(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		TextField("User", &value, TextFieldOptions{LeadingIcon: "user"})
	}, 400, 240)
	before := baseline()
	r := find(t, tt, "User")
	tt.ClickAt(r.X+40, r.Y+r.H+20)
	tt.Type("ab")
	if value != "ab" || !appended(before, sound.Tick) {
		t.Fatalf("value %q cues %v", value, sound.Recent())
	}
}

func TestTextFieldTakesOneBinding(t *testing.T) {
	panics(t, "TextField both bindings", func() {
		s, buf := "", ui.NewTextBuffer("")
		ui.Render(func() { TextField("x", &s, TextFieldOptions{Buffer: buf}) }, 10, 10, 1)
	})
	panics(t, "TextField no binding", func() {
		ui.Render(func() { TextField("x", nil, TextFieldOptions{}) }, 10, 10, 1)
	})
}

func TestIntegerField(t *testing.T) {
	slave, changes := 1, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if IntegerField("Slave", &slave, IntegerFieldOptions{Min: 1, Max: 247}).Changed() {
			changes++
		}
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Increase Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 2 || changes != 1 || !appended(before, sound.Tick) {
		t.Fatalf("slave %d changes %d", slave, changes)
	}
	if err := tt.Click("Decrease Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 1 {
		t.Fatalf("decrease gave %d", slave)
	}
	for range 300 {
		if err := tt.Click("Increase Slave"); err != nil {
			t.Fatal(err)
		}
	}
	if slave != 247 {
		t.Errorf("arrows ran past the bound to %d", slave)
	}
}

func TestIntegerFieldTyping(t *testing.T) {
	slave := 1
	tt := ui.NewTester(func() {
		IntegerField("Slave", &slave, IntegerFieldOptions{Min: 1, Max: 247})
	}, 300, 200)
	right := find(t, tt, "Decrease Slave")
	tt.ClickAt(right.X+right.W+12, right.Y+right.H/2)
	tt.Type("9")
	if slave != 91 && slave != 19 {
		t.Fatalf("typing gave %d, want the typed digit kept", slave)
	}
	keep := slave
	tt.Type("9999")
	if slave != keep {
		t.Fatalf("out of range text moved the value to %d", slave)
	}
}

func TestIntegerFieldPanics(t *testing.T) {
	panics(t, "IntegerField value", func() {
		ui.Render(func() { IntegerField("n", nil, IntegerFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "IntegerField range", func() {
		n := 5
		ui.Render(func() { IntegerField("n", &n, IntegerFieldOptions{Min: 9, Max: 1}) }, 10, 10, 1)
	})
	panics(t, "IntegerField step", func() {
		n := 5
		ui.Render(func() { IntegerField("n", &n, IntegerFieldOptions{Step: -1}) }, 10, 10, 1)
	})
}
