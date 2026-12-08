package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Package is a published package.
type Package struct {
	Name, Version, Description, License string
	Downloads                           int
}

// PackageCardOptions are the copy knobs of PackageCard.
type PackageCardOptions struct {
	Copy string
	// Install words the command, "%s" taking name then version.
	Install string
	// Download words the count, "%s" taking it compacted.
	Download string
}

// PackageCard shows a package, stats and install copy; cue Pop.
func PackageCard(p Package, o PackageCardOptions) (root, copy ui.Element) {
	c := ui.Current()
	if p.Name == "" || p.Version == "" || p.Downloads < 0 {
		panic(fmt.Sprintf("code: PackageCard %q needs a name, a version and downloads", p.Name))
	}
	def(&o.Copy, "Copy install")
	def(&o.Install, "go get %s@%s")
	def(&o.Download, "%s downloads")
	t := c.Theme()
	cmd := fmt.Sprintf(o.Install, p.Name, p.Version)
	root = kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Label(p.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Children(func() {
			ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)).
				Children(func() { ui.Icon(iconPackage).Style(s.Width(20), s.Height(20)) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(p.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(p.Version, s.Palette.Accent)
				})
				if p.Description != "" {
					kit.Muted(p.Description).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true))
				}
			})
		})
		ui.Row().Style(s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
			stat := func(glyph, text string) {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
			stat("download", fmt.Sprintf(o.Download, compact(p.Downloads)))
			if p.License != "" {
				stat("scale", p.License)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Radius(t.Radius)).Children(func() {
			ui.Text("$").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			ui.Text(cmd).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			copy = copyButton(o.Copy, cmd)
		})
	})
	copy.OnClick(func() {
		kit.Log("PackageCard", "copied")
	})
	return root, copy
}
