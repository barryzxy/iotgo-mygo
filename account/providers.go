package account

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

	"github.com/barryzxy/iotgo-mygo/brand"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProvidersOptions word the buttons; Continue takes the provider.
type ProvidersOptions struct{ Continue string }

// Providers chooses a sign-in provider; cue Tap.
func Providers(providers []string, chosen *string, o ProvidersOptions) ui.Element {
	c := ui.Current()
	if len(providers) == 0 || chosen == nil {
		panic("account: Providers needs providers and selection")
	}
	unique("Providers", providers)
	def(&o.Continue, "Continue with %s")
	t := ui.Untrack(c.Theme)
	// 选择先镜像成信号：勾与底色绑在它上面，点一下才跟得上。
	sel := ptrString(chosen)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, provider := range providers {
			b := providerButton(provider, o.Continue, func() bool { return sel.Get() == provider }).Key(provider)
			kit.Stagger(root, b, i)
			b.OnClick(func() {
				sel.Set(provider)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Providers", "selected", "index", i)
			})
		}
	})
	return root
}

// providerButton is a full-width provider row with a letter tile.
func providerButton(provider, format string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	inks := []s.Color{s.Palette.Accent, s.Palette.Danger, s.Palette.Success, s.Palette.Warning}
	sum := 0
	for _, r := range provider {
		sum += int(r)
	}
	ink := inks[sum%len(inks)]
	b := kit.Press(ui.ButtonBase().Label(provider).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Checked(on))
	bHot := wireHover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
	}, ui.Snappy).Get))
	b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			providerTile(provider, ink)
			ui.Textf(format, provider).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Show(on, func() {
				kit.Arrive(glyph("check", 16).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.4}, 0).Key("check")
			})
		})
	})
}

// providerTile shows a brand logo, else a letter tile.
func providerTile(provider string, ink s.Color) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if svg := brand.Get(provider); svg != nil {
		ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).
			Children(func() { ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		return
	}
	letter := strings.ToUpper(string([]rune(provider)[:1]))
	ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink)).
		Children(func() {
			ui.Text(letter).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
}
