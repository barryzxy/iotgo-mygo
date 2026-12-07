package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArrowButton slides its arrow right on hover.
func ArrowButton(label string) ui.Element {
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		ui.Icon(icon.Must("arrow-right")).Style(
			s.Width(theme.IconSizePx), s.Height(theme.IconSizePx),
			s.Translate(0, 0),
			s.Hover(s.Translate(4, 0)),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}),
		)
	})
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root
}
