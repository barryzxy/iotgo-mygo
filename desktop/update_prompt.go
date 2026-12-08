package desktop

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpdatePromptOptions word the prompt; Title formats the app name.
type UpdatePromptOptions struct{ Icon, Title, Version, Install, Later string }

// UpdatePrompt offers a new version; Install cues Success, Later Tap.
func UpdatePrompt(app, version string, notes []string, o UpdatePromptOptions) (root, install, later ui.Element) {
	def(&o.Icon, "download")
	def(&o.Title, "A new version of %s is ready")
	def(&o.Version, "Version %s")
	def(&o.Install, "Install update")
	def(&o.Later, "Later")
	if strings.TrimSpace(app) == "" || strings.TrimSpace(version) == "" {
		panic(fmt.Sprintf("desktop: UpdatePrompt %q needs an app and a version", app))
	}
	t := theme()
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5))).Role(ui.RoleAlertDialog).Label(fmt.Sprintf(o.Title, app))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			kit.Arrive(tile(o.Icon, t.Accent, t.Space(11)).Style(s.Radius(t.Radius*2)), s.Transform{Y: -t.Space(1), Scale: 0.8}, 0)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Textf(o.Title, app).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill))
				ui.Textf(o.Version, version).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(t.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
		})
		if len(notes) > 0 {
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(t.SurfaceHover))
			list.Children(func() {
				for i, n := range notes {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Key(i)
					kit.Stagger(list, row, i).Children(func() {
						glyph("check", 14).Style(s.TextColor(t.Success))
						ui.Text(n).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
					})
				}
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			later = kit.Press(ui.ButtonBase().Label(o.Later).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(t.Border)))
			laterHot := kit.Hover(later)
			later.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(laterHot.Get()))
			}, ui.Snappy).Get))
			later.Children(func() {
				ui.Text(o.Later).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
			})
			install = kit.Press(ui.ButtonBase().Label(o.Install).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999)))
			installHot := kit.Hover(install)
			install.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.Text, 0.12*unit(installHot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(t.AccentText))
			install.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("download", 14)
					ui.Text(o.Install).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(44)), s.SingleLine(true))
				})
			})
		}).Key("actions")
		later.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("UpdatePrompt", "later")
		})
		install.OnClick(func() {
			sound.Play(sound.Success)
			kit.Log("UpdatePrompt", "install")
		})
	})
	return root, install, later
}
