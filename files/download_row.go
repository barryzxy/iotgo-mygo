package files

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DownloadRowOptions word the download.
type DownloadRowOptions struct {
	Open, Of, Done string
	// Left words the time to go, "%s" taking FormatLeft.
	Left       string
	FormatLeft func(seconds float64) string
}

// leftText words seconds to wait: 45s, 12m 4s, 9d.
func leftText(secs float64) string {
	s := math.Floor(secs)
	switch {
	case s < 60:
		return fmt.Sprintf("%.0fs", s)
	case s < 3600:
		return fmt.Sprintf("%.0fm %.0fs", math.Floor(s/60), math.Mod(s, 60))
	case s < 48*3600:
		return fmt.Sprintf("%.0fh %.0fm", math.Floor(s/3600), math.Floor(math.Mod(s, 3600)/60))
	}
	return fmt.Sprintf("%.0fd", math.Floor(s/86400))
}

// DownloadRow shows progress, speed and time left; cue Success.
func DownloadRow(item FileItem, progress float64, speed int64, opened *bool, o DownloadRowOptions) (root, open ui.Element) {
	c := ui.Current()
	validFile("DownloadRow", item)
	if speed < 0 || opened == nil || !(progress >= 0 && progress <= 1) || math.IsInf(progress, 0) {
		panic(fmt.Sprintf("files: DownloadRow %q needs progress in [0,1], a speed and bound state", item.Name))
	}
	def(&o.Open, "Open")
	def(&o.Of, "of")
	def(&o.Done, "Done")
	def(&o.Left, "%s left")
	if o.FormatLeft == nil {
		o.FormatLeft = leftText
	}
	t := c.Theme()
	done := progress >= 1
	got := uploaded(UploadItem{Size: item.Size, Progress: progress})
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleGroup).Label(item.Name)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(1)}, 0)
	root.Row().AlignItems(style.Center).Children(func() {
		fileTile(item, t.Space(9))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill), style.SingleLine(true))
			ink := style.Palette.Accent
			if done {
				ink = style.Palette.Success
			}
			progressBar(progress, ink)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
				if done {
					ui.Icon(icon.Must("circle-check")).Size(12, 12).Style(style.TextColor(style.Palette.Success))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Done).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Success))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(item.Size).Style(style.FontSize(t.Rem(0.75)))
					return
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				sizeText(got).Style(style.FontSize(t.Rem(0.75)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Of).Style(style.FontSize(t.Rem(0.75)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				sizeText(item.Size).Style(style.FontSize(t.Rem(0.75)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
				ui.Row().Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(speed).Style(style.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("/s").Style(style.FontSize(t.Rem(0.75)))
				})
				if speed > 0 {
					secs := float64(item.Size-got) / float64(speed)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Left, o.FormatLeft(secs))).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				}
			})
		})
		if done {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("open")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			open = kit.Press(ui.ButtonBase().Label(o.Open).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))).Transition(kit.Pop)
			open.Background(open.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(open.Hovered())), ui.Snappy)).TextColor(style.Palette.AccentText).
				Children(func() { ui.Text(o.Open).Style(style.FontWeight(style.Bold), style.NoShrink(true)) })
		}
	})
	if done && open.Clicked() && !*opened {
		*opened = true
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("DownloadRow", "opened")
	}
	return root, open
}
