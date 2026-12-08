package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Panel is a bordered surface box; its size animates.
func Panel(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true})).Children(content)
}
