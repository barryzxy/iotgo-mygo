package form

import (
	"hash/fnv"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFormCard(t *testing.T) {
	before := baseline()
	tt := ui.NewTester(func() {
		FormCard("Account", FormCardOptions{Description: "Your details"}, func() {
			ui.Text("body")
		})
	}, 400, 300)
	settles(t, tt, "FormCard")
	find(t, tt, "Your details")
	find(t, tt, "body")
	click(t, tt, "Save")
	click(t, tt, "Cancel")
	cues(t, before, sound.Tap, sound.Tap)
	panics(t, "nil content", func() { render(func() { FormCard("A", FormCardOptions{}, nil) }) })
}

func TestFormSection(t *testing.T) {
	tt := ui.NewTester(func() {
		FormSection("Billing", FormSectionOptions{Description: "Where we send invoices"}, func() { ui.Text("body") })
	}, 400, 200)
	settles(t, tt, "FormSection")
	if find(t, tt, "Where we send invoices").Y >= find(t, tt, "body").Y {
		t.Error("description not above the fields")
	}
	panics(t, "empty title", func() { render(func() { FormSection("", FormSectionOptions{}, func() {}) }) })
}

func TestFormRowStacksWhenNarrow(t *testing.T) {
	view := func() {
		FormRow([]func(){func() { ui.Text("first") }, func() { ui.Text("last") }})
	}
	wide := ui.NewTester(view, 800, 200)
	wide.Advance(time.Second)
	if a, b := find(t, wide, "first"), find(t, wide, "last"); a.Y != b.Y || a.X >= b.X {
		t.Errorf("wide: %v and %v not side by side", a, b)
	}
	narrow := ui.NewTester(view, 300, 200)
	narrow.Advance(time.Second)
	if a, b := find(t, narrow, "first"), find(t, narrow, "last"); a.Y >= b.Y {
		t.Errorf("narrow: %v and %v not stacked", a, b)
	}
	panics(t, "no fields", func() { render(func() { FormRow(nil) }) })
}

func TestFieldGroup(t *testing.T) {
	var name string
	tt := ui.NewTester(func() {
		FieldGroup("Name", FieldGroupOptions{Help: "As on your card", Error: "Too short"}, func() {
			ui.TextInput(ptrString(&name))
		})
	}, 400, 200)
	find(t, tt, "As on your card")
	typeInto(t, tt, "Name", "Ada")
	if name != "Ada" {
		t.Fatalf("label click did not focus the input: %q", name)
	}
	find(t, tt, "Too short")
	panics(t, "nil control", func() { render(func() { FieldGroup("A", FieldGroupOptions{}, nil) }) })
}

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

func TestFieldsetDisablesItsFields(t *testing.T) {
	build := func(off bool, clicks *int) func() {
		return func() {
			Fieldset("Shipping", FieldsetOptions{Disabled: off}, func() {
				ui.Button("Inside").OnClick(func() { *clicks++ })
			})
		}
	}
	clicks := 0
	tt := ui.NewTester(build(true, &clicks), 400, 200)
	find(t, tt, "Shipping")
	click(t, tt, "Inside")
	settles(t, tt, "Fieldset off")
	if clicks != 0 {
		t.Errorf("%d clicks; a disabled fieldset let one through", clicks)
	}
	tt = ui.NewTester(build(false, &clicks), 400, 200)
	find(t, tt, "Shipping")
	click(t, tt, "Inside")
	settles(t, tt, "Fieldset on")
	if clicks != 1 {
		t.Errorf("%d clicks; the enabled field should count one", clicks)
	}
}

func TestStepHeader(t *testing.T) {
	tt := ui.NewTester(func() { StepHeader([]string{"Cart", "Address", "Pay"}, 0) }, 500, 100)
	find(t, tt, "1")
	find(t, tt, "Pay")
	settles(t, tt, "StepHeader")
	panics(t, "step past the end", func() { render(func() { StepHeader([]string{"A"}, 1) }) })
}

// TestStepHeaderChecksPastSteps 换一步时，走完的那步换成勾、当前步弹出。
func TestStepHeaderChecksPastSteps(t *testing.T) {
	tt := ui.NewTester(func() { StepHeader([]string{"Cart", "Address", "Pay"}, 1) }, 500, 100)
	if !tt.Animating() {
		t.Error("no pop or fill on a new step")
	}
	settles(t, tt, "StepHeader step")
	if tt.HasText("1") {
		t.Error("finished step still numbered; want a check")
	}
}

func TestFieldGroupShakesOnFirstError(t *testing.T) {
	var name string
	tt := ui.NewTester(func() {
		FieldGroup("Name", FieldGroupOptions{Error: "Required"}, func() {
			ui.TextInput(ptrString(&name))
		})
	}, 400, 200)
	var frames []uint64
	for range 15 {
		tt.Advance(20 * time.Millisecond)
		frames = append(frames, shot(tt))
	}
	settles(t, tt, "FieldGroup first error")
	if !slices.ContainsFunc(frames, func(h uint64) bool { return h != shot(tt) }) {
		t.Error("first error did not shake")
	}
}
