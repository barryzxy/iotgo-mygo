package display

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Locale is a language pill cross-fading on change.
func Locale(label func() string) ui.Element {
	return ui.Text(label).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
		Accent)).ContentTransition(ui.ContentTransition{})
}
