package feedback

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestEmptyState(t *testing.T) {
	tt := ui.NewTester(func() {
		EmptyState("inbox", "No messages", "Mail you get shows here.", "Compose")
	}, 400, 400)
	settles(t, tt, "EmptyState rise")
	before := baseline()
	click(t, tt, "Compose")
	cues(t, before, sound.Tap)
	ui.NewTester(func() {
		if _, act := EmptyState("inbox", "Nothing", "", ""); act.Valid() {
			t.Error("no action, yet an action element")
		}
	}, 200, 200)
}

func TestErrorState(t *testing.T) {
	before := baseline()
	tt := ui.NewTester(func() {
		ErrorState("The server did not answer.", ErrorStateOptions{Retry: "Again"})
	}, 400, 400)
	find(t, tt, "Something went wrong")
	settles(t, tt, "shake")
	click(t, tt, "Again")
	cues(t, before, sound.Error, sound.Tap)
}

func TestSuccessState(t *testing.T) {
	before := baseline()
	tt := ui.NewTester(func() { SuccessState("Payment done", "A receipt is on its way.", "View order") }, 400, 400)
	settles(t, tt, "check")
	click(t, tt, "View order")
	cues(t, before, sound.Success, sound.Tap)
}

func TestNotFound(t *testing.T) {
	tt := ui.NewTester(func() {
		NotFound(NotFoundOptions{Home: "Back"})
	}, 400, 400)
	find(t, tt, "404")
	find(t, tt, "Page not found")
	settles(t, tt, "NotFound rise")
	before := baseline()
	click(t, tt, "Back")
	cues(t, before, sound.Tap)
}
