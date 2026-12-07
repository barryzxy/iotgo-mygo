package display

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Version is a version pill cross-fading on change.
func Version(version string) ui.Element {
	if version == "" {
		panic("display: Version needs a version")
	}

	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text("v"+strings.TrimPrefix(version, "v")).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).ContentTransition(ui.ContentTransition{})
}
