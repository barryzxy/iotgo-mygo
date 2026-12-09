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
	t := ui.Untrack(c.Theme)
	done := progress >= 1
	got := uploaded(UploadItem{Size: item.Size, Progress: progress})
	root = kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleGroup).Label(item.Name)
	kit.Arrive(root, style.Transform{Y: t.Space(1)}, 0)
	root.Style(style.Direction(style.Horizontal)).Style(style.Align(style.Center)).Children(func() {
		fileTile(item, t.Space(9))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
			ui.Text(item.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill), style.SingleLine(true))
			ink := style.Palette.Accent
			if done {
				ink = style.Palette.Success
			}
			// progress 是入参快照，本件没有自己的进度信号，槽就直接落在这个数上。
			progressBar(func() float64 { return progress }, func() style.Color { return ink })
			ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
				if done {
					ui.Icon(icon.Must("circle-check")).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.Success))
					ui.Text(o.Done).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Success))
					kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
					sizeText(item.Size).Style(style.FontSize(t.Rem(0.75)))
					return
				}
				sizeText(got).Style(style.FontSize(t.Rem(0.75)))
				kit.Muted(o.Of).Style(style.FontSize(t.Rem(0.75)))
				sizeText(item.Size).Style(style.FontSize(t.Rem(0.75)))
				kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
				ui.Row().Children(func() {
					sizeText(speed).Style(style.FontSize(t.Rem(0.75)))
					kit.Muted("/s").Style(style.FontSize(t.Rem(0.75)))
				})
				if speed > 0 {
					secs := float64(item.Size-got) / float64(speed)
					kit.Muted("·").Style(style.FontSize(t.Rem(0.75)))
					kit.Muted(fmt.Sprintf(o.Left, o.FormatLeft(secs))).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
				}
			})
		})
		if done {
			open = kit.Press(ui.ButtonBase().Label(o.Open).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))).Style(kit.Pop).Key("open")
			// 悬停态改由 kit.Hover 交付：1.0 的 Hovered() 轮询没有了，OnHover 把状态写进信号，
			// 颜色再绑这个信号，鼠标进出才有东西可补间。用主题字段而不是 s.Palette.* 来做
			// Mix——调色板的引用参与混色会当成黑色算。
			openHot := kit.Hover(open)
			open.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(openHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText)).
				Children(func() { ui.Text(o.Open).Style(style.FontWeight(style.Bold), style.NoShrink(true)) })
		}
	})
	open.OnClick(func() {
		if done && !*opened {
			*opened = true
			sound.Play(sound.Success)
			kit.Log("DownloadRow", "opened")
		}
	})
	return root, open
}
