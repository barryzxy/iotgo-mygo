package button

import (
	"github.com/barryzxy/iotgo-mygo/brand"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// ProviderButton is a sign-in button with a provider icon.
func ProviderButton(c *ui.Context, label, iconName string) ui.Element {
	t := c.Theme()
	root := textBase(c, label).Border(1, t.Border).Justify(ui.Center)
	bg := t.Surface
	if root.Pressed() {
		bg = t.SurfacePressed
	} else if root.Hovered() {
		bg = t.SurfaceHover
	}
	root.Background(root.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
		providerGlyph(c, iconName)
		ui.Text(c, label).SingleLine()
	})
	if root.Clicked() {
		sound.Play(sound.Tap)
	}
	return root
}

// providerGlyph draws a brand logo, else a Lucide icon.
func providerGlyph(c *ui.Context, name string) {
	if svg := brand.Get(name); svg != nil {
		ui.Icon(c, svg).Size(theme.IconSizePx, theme.IconSizePx)
		return
	}
	ui.Icon(c, icon.Must(name)).Size(theme.IconSizePx, theme.IconSizePx)
}
