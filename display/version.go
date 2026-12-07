package display

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Version is a version pill cross-fading on change.
func Version(version func() string) ui.Element {
	return ui.Text(func() string {
		v := version()
		if v == "" {
			panic("display: Version needs a version")
		}
		return "v" + strings.TrimPrefix(v, "v")
	}).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).ContentTransition(ui.ContentTransition{})
}
