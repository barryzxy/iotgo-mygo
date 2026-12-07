package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconLabel pairs an icon and text with motion.
func IconLabel(label, iconName string) ui.Element {
	b := textBase(label).Style(
		s.TextColor(s.Palette.Text),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		surface(s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
	).Children(func() {
		ui.Icon(icon.Must(iconName)).Style(
			s.Width(theme.IconSizePx), s.Height(theme.IconSizePx),
			s.Translate(0, 0),
			s.Hover(s.Translate(2, 0)),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}),
		)
		ui.Text(label).Style(s.SingleLine(true))
	})
	return kit.Click(b, sound.Tap, nil)
}
