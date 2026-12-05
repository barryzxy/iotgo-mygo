package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// RefreshButton spins its icon while refreshing.
func RefreshButton(c *ui.Context, label string, refreshing bool) ui.Element {
	t := c.Theme()
	root := textBase(c, label).Border(1, t.Border).Background(t.Surface)
	root.Children(func() {
		glyph := ui.Icon(c, icon.Must("refresh-cw")).Size(theme.IconSizePx, theme.IconSizePx)
		if refreshing {
			glyph.Rotate(glyph.Loop("spin", time.Second, ui.Linear) * 360)
		}
		ui.Text(c, label).SingleLine()
	})
	if root.Clicked() {
		sound.Play(sound.Tap)
	}
	return root
}
