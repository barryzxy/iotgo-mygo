package display

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delta is a signed change colored up or down.
func Delta(value func() float64) ui.Element {
	return kit.Numeric(func() string {
		v := value()
		if !finite(v) {
			panic("display: Delta value must be finite")
		}
		return fmt.Sprintf("%+.1f", v)
	}).Style(s.Dynamic(func() s.Attr {
		v := value()
		if v > 0 {
			return s.TextColor(s.Palette.Success)
		}
		if v < 0 {
			return s.TextColor(s.Palette.Danger)
		}
		return s.TextColor(s.Palette.TextMuted)
	}))
}
