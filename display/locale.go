package display

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Locale 是一枚语言胶囊，换语言时交叉淡入。
func Locale(label func() string) ui.Element {
	return ui.Text(label).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
		Accent)).ContentTransition(ui.ContentTransition{})
}
