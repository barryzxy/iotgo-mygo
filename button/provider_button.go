package button

import (
	"github.com/barryzxy/iotgo-mygo/brand"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProviderButton is a sign-in button with a provider icon.
func ProviderButton(label, iconName string) ui.Element {
	root := textBase(label).Style(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.Center),
		surface(s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
	).Children(func() {
		providerGlyph(iconName)
		ui.Text(label).Style(s.SingleLine(true))
	})
	root.OnClick(func() {
		sound.Play(sound.Tap)
	})
	return root
}

// providerGlyph draws a brand logo, else a Lucide icon.
func providerGlyph(name string) {
	if svg := brand.Get(name); svg != nil {
		ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		return
	}
	ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
}
