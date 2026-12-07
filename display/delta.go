package display

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delta is a signed change colored up or down.
func Delta(value float64) ui.Element {
	if !finite(value) {
		panic("display: Delta value must be finite")
	}

	color := s.Palette.TextMuted
	if value > 0 {
		color = s.Palette.Success
	} else if value < 0 {
		color = s.Palette.Danger
	}
	return kit.Numeric(fmt.Sprintf("%+.1f", value)).Style(s.TextColor(color))
}
