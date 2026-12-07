package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// shown reads the text inside the number field named name.
func shown(t *testing.T, tt *ui.Tester, name string) string {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("no text field named %q", name)
	}
	return a.Value
}

// typeInto focuses the field named name and writes at its end.
func typeInto(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	r := find(t, tt, name)
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func TestNumberInputTyping(t *testing.T) {
	port := 502.0
	tt := ui.NewTester(func() {
		NumberInput("Port", &port, NumberInputOptions{Min: 1, Max: 65535, Step: 1})
	}, 300, 200)
	before := baseline()
	typeInto(t, tt, "Port")
	tt.Type("1")
	if port != 5021 || !appended(before, sound.Tick) {
		t.Fatalf("typed a digit: %v cues %v", port, sound.Recent())
	}
	keep := port
	tt.Type("999999")
	if port != keep {
		t.Fatalf("text past the bound moved the value to %v", port)
	}
}

func TestNumberInputArrows(t *testing.T) {
	slave, changes := 1.0, 0
	tt := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if NumberInput("Slave", &slave, NumberInputOptions{Min: 1, Max: 3, Step: 1}).Changed() {
			changes++
		}
	}, 300, 200)
	if err := tt.Click("Increase Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 2 || changes != 1 {
		t.Fatalf("one step up: %v after %d changes", slave, changes)
	}
	for range 10 {
		if err := tt.Click("Increase Slave"); err != nil {
			t.Fatal(err)
		}
	}
	if slave != 3 {
		t.Errorf("the arrow ran past the bound to %v", slave)
	}
	if err := tt.Click("Decrease Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 2 {
		t.Errorf("one step down gave %v", slave)
	}
}

func TestNumberInputKeepsFractionalSteps(t *testing.T) {
	scale := 0.1
	tt := ui.NewTester(func() {
		NumberInput("Scale", &scale, NumberInputOptions{Min: -1, Max: 1, Step: 0.1})
	}, 300, 200)
	for range 3 {
		if err := tt.Click("Increase Scale"); err != nil {
			t.Fatal(err)
		}
	}
	if scale != 0.4 {
		t.Errorf("three tenths from a tenth gave %v, want the tails rounded off", scale)
	}
}

func TestNumberInputTakesWhatTheAppSets(t *testing.T) {
	days := 7.0
	tt := ui.NewTester(func() {
		NumberInput("Days", &days, NumberInputOptions{Min: 0, Max: 3650, Step: 1})
	}, 300, 200)
	typeInto(t, tt, "Days")
	tt.Type("99")
	if shown(t, tt, "Days") != "799" {
		t.Fatalf("the draft did not stay in the box: %q", shown(t, tt, "Days"))
	}
	days = 30
	tt.Frame()
	if shown(t, tt, "Days") != "30" {
		t.Errorf("the app set 30, and the field shows %q", shown(t, tt, "Days"))
	}
}

func TestNumberInputSuffixKeepsTheNumberAlone(t *testing.T) {
	// A unit painted inside the box is copy, not part of the value: the field
	// still shows the number on its own, the arrow still steps it, and a digit
	// typed next to the unit still parses as a number.
	ms := 5000.0
	tt := ui.NewTester(func() {
		NumberInput("Timeout", &ms, NumberInputOptions{Min: 0, Max: 60000, Step: 100, Suffix: "ms"})
	}, 300, 200)
	if got := shown(t, tt, "Timeout"); got != "5000" {
		t.Fatalf("the unit came into the field's own text: %q", got)
	}
	if err := tt.Click("Increase Timeout"); err != nil {
		t.Fatal(err)
	}
	if ms != 5100 {
		t.Fatalf("one step up with a unit in the box gave %v", ms)
	}
	typeInto(t, tt, "Timeout")
	tt.Type("9")
	if ms != 51009 {
		t.Fatalf("a digit typed beside the unit gave %v", ms)
	}
}

func TestNumberInputPutsADraftBackOnBlur(t *testing.T) {
	days := 7.0
	tt := ui.NewTester(func() {
		NumberInput("Days", &days, NumberInputOptions{Min: 0, Max: 3650, Step: 1})
		NumberInput("Other", new(float64), NumberInputOptions{Max: 9})
	}, 300, 300)
	typeInto(t, tt, "Days")
	tt.Type("x")
	if days != 7 || shown(t, tt, "Days") != "7x" {
		t.Fatalf("a draft that is not a number: %v shown %q", days, shown(t, tt, "Days"))
	}
	typeInto(t, tt, "Other")
	tt.Frame()
	if shown(t, tt, "Days") != "7" {
		t.Errorf("the field let go, and it still shows %q", shown(t, tt, "Days"))
	}
}

func TestNumberInputNoStepper(t *testing.T) {
	tt := ui.NewTester(func() {
		NumberInput("Width", new(float64), NumberInputOptions{NoStepper: true, Max: 100})
	}, 300, 200)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Increase Width"); ok {
		t.Error("NoStepper still drew the arrows")
	}
}

func TestNumberInputPanics(t *testing.T) {
	panics(t, "NumberInput value", func() {
		ui.Render(func() { NumberInput("n", nil, NumberInputOptions{}) }, 10, 10, 1)
	})
	panics(t, "NumberInput bounds", func() {
		n := 5.0
		ui.Render(func() { NumberInput("n", &n, NumberInputOptions{Min: 9, Max: 1}) }, 10, 10, 1)
	})
	panics(t, "NumberInput step", func() {
		n := 5.0
		ui.Render(func() { NumberInput("n", &n, NumberInputOptions{Step: -1}) }, 10, 10, 1)
	})
}
