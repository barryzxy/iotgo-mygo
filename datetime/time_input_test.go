package datetime

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTimeInputDelegatesToTimePicker(t *testing.T) {
	at := time.Date(2026, 3, 2, 9, 30, 0, 0, time.UTC)
	tt := ui.NewTester(func(c *ui.Context) {
		TimeInput(c, "Alarm", &at, TimeInputOptions{Step: 15})
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(time.Second)
	if at.Hour() != 10 {
		t.Errorf("at %v, want the hour stepped", at)
	}
	settles(t, tt, "TimeInput spin")
}
