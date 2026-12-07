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
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.Center))
	bg := s.Palette.Surface
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Pressed() {
		bg = s.Palette.SurfacePressed
	} else if root.Hovered() {
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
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
