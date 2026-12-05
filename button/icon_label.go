package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// IconLabel pairs an icon and text with motion.
func IconLabel(c *ui.Context, label, iconName string) ui.Element {
	t := c.Theme()
	b := textBase(c, label).TextColor(t.Text)
	bg := t.Surface
	if b.Pressed() {
		bg = t.SurfacePressed
	} else if b.Hovered() {
		bg = t.SurfaceHover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Border(1, t.Border).Children(func() {
		glyph := ui.Icon(c, icon.Must(iconName)).Size(theme.IconSizePx, theme.IconSizePx)
		glyph.Translate(glyph.AnimateTo("nudge", 2*unit(b.Hovered()), ui.Snappy), 0)
		ui.Text(c, label).SingleLine()
	})
	kit.Clicked(b, sound.Tap)
	return b
}
