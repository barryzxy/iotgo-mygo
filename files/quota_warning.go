package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuotaWarningOptions word the banner.
type QuotaWarningOptions struct {
	// Format words fullness, "%.0f" taking the percent.
	Format, Title, Of, Upgrade, Upgraded string
}

// QuotaWarning is a near-full storage banner with Upgrade; cue Warning.
func QuotaWarning(used, total int64, upgraded *bool, o QuotaWarningOptions) (root, upgrade ui.Element) {
	c := ui.Current()
	if used < 0 || total <= 0 || used > total || upgraded == nil {
		panic("files: QuotaWarning needs usage within a positive total and bound state")
	}
	def(&o.Format, "%.0f%% full")
	def(&o.Title, "Storage almost full")
	def(&o.Of, "of")
	def(&o.Upgrade, "Upgrade")
	def(&o.Upgraded, "Plan upgraded")
	t := c.Theme()
	ink := s.Palette.Warning
	if *upgraded {
		ink = s.Palette.Success
	}
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius)).Role(ui.RoleStatus).Label(o.Title)
	root.Background(root.AnimateColor("bg", ink.Alpha(0.08), ui.Smooth)).Border(1, root.AnimateColor("line", ink.Alpha(0.4), ui.Smooth))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			glyph := "triangle-alert"
			if *upgraded {
				glyph = "circle-check"
			}
			// TODO(mygo 1.0): .Background(ink.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(9), t.Space(9)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.16)), s.TextColor(ink)).
				Children(func() { ui.Icon(icon.Must(glyph)).Size(18, 18).ContentTransition(ui.ContentTransition{}) })
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				title := o.Title
				if *upgraded {
					title = o.Upgraded
				}
				ui.Text(title).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(used).Style(s.FontSize(t.Rem(0.8)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Of).Style(s.FontSize(t.Rem(0.8)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(total).Style(s.FontSize(t.Rem(0.8)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("·").Style(s.FontSize(t.Rem(0.8)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Format, 100*float64(used)/float64(total))).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !*upgraded {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("upgrade")
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				upgrade = kit.Press(ui.ButtonBase().Label(o.Upgrade).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Transition(kit.Pop)
				upgrade.Background(upgrade.AnimateColor("bg", t.Warning.Mix(t.Text, 0.15*unit(upgrade.Hovered())), ui.Snappy)).TextColor(s.Palette.Background).
					Children(func() { ui.Text(o.Upgrade).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
			}
		})
		progressBar(float64(used)/float64(total), ink)
	})
	if !*upgraded && upgrade.Clicked() {
		*upgraded = true
		root.SetChanged()
		sound.Play(sound.Warning)
		kit.Log("QuotaWarning", "upgraded")
	}
	return root, upgrade
}
