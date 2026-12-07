package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RefreshButton spins its icon while refreshing.
func RefreshButton(label string, refreshing any) ui.Element {
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Show(func() bool { return readBool(refreshing) }, func() {
			spin := ui.Loop(time.Second, ui.Linear)
			ui.Icon(icon.Must("refresh-cw")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return spin.Get() * 360 }))
		})
		ui.Show(func() bool { return !readBool(refreshing) }, func() {
			ui.Icon(icon.Must("refresh-cw")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
	kit.Click(root, sound.Tap, nil)
	return root
}
