package datetime

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// TimeInputOptions tunes a TimeInput; the native MyGo name for TimePicker.
type TimeInputOptions = TimePickerOptions

// TimeInput is TimePicker under MyGo's native name; both stay in sync.
func TimeInput(c *ui.Context, label string, at *time.Time, o TimeInputOptions) ui.Element {
	return TimePicker(c, label, at, o)
}
