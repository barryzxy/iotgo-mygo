package form

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestInlineForm(t *testing.T) {
	var value string
	before := baseline()
	tt := ui.NewTester(func() {
		InlineForm("Email", &value, InlineFormOptions{})
	}, 400, 100)
	click(t, tt, "Submit")
	typeInto(t, tt, "Email", "  ")
	click(t, tt, "Submit")
	// A blank value sends nothing, so the button plays no cue.
	cues(t, before)
	typeInto(t, tt, "Email", "ada@example.com")
	click(t, tt, "Submit")
	cues(t, before, sound.Send)
}

func TestWizard(t *testing.T) {
	at := 0
	before := baseline()
	tt := ui.NewTester(func() {
		Wizard([]string{"One", "Two"}, &at, func(i int) { ui.Textf("page %d", i) },
			WizardOptions{})
	}, 500, 300)
	find(t, tt, "page 0")
	click(t, tt, "Next")
	settles(t, tt, "Wizard")
	if at != 1 || !tt.HasText("page 1") || tt.HasText("page 0") {
		t.Fatalf("at %d, texts %q", at, tt.Texts())
	}
	click(t, tt, "Finish")
	click(t, tt, "Back")
	settles(t, tt, "Wizard back")
	if at != 0 || !tt.HasText("page 0") {
		t.Errorf("back went to %d", at)
	}
	cues(t, before, sound.Tap, sound.Success, sound.Tap)
	panics(t, "nil pages", func() {
		render(func() { Wizard([]string{"A"}, &at, nil, WizardOptions{}) })
	})
}

func TestSurvey(t *testing.T) {
	answers := []int{-1, -1}
	qs := []Question{{"Tabs or spaces?", []string{"Tabs", "Spaces"}}, {"Light or dark?", []string{"Light", "Dark"}}}
	before := baseline()
	tt := ui.NewTester(func() {
		Survey(qs, &answers, SurveyOptions{})
	}, 400, 300)
	find(t, tt, "1 of 2")
	click(t, tt, "Spaces")
	settles(t, tt, "Survey")
	if answers[0] != 1 || !tt.HasText("Light or dark?") || tt.HasText("Tabs or spaces?") {
		t.Fatalf("answers %v, texts %q", answers, tt.Texts())
	}
	click(t, tt, "Back")
	settles(t, tt, "Survey back")
	find(t, tt, "Tabs or spaces?")
	click(t, tt, "Spaces")
	click(t, tt, "Dark")
	settles(t, tt, "Survey end")
	find(t, tt, "Thanks for your answers.")
	if answers[1] != 1 {
		t.Errorf("answers %v", answers)
	}
	cues(t, before, sound.Select, sound.Tap, sound.Select, sound.Select)
	short := []int{-1}
	panics(t, "answer slots", func() { render(func() { Survey(qs, &short, SurveyOptions{}) }) })
	bad := []int{5, -1}
	panics(t, "answer out of range", func() { render(func() { Survey(qs, &bad, SurveyOptions{}) }) })
}
