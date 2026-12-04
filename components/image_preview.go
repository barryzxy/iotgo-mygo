package components

import (
	"os"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// LoadImage 读取图片文件并解码成 ui.ImageSource，供 ImagePreview/choices 等复用。
//
// 放在组件包是为了让调用方不必自己引入 os + DecodeImage；纯 IO，无 UI 依赖。
func LoadImage(path string) (ui.ImageSource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ui.DecodeImage(data)
}

// ImagePreviewProps 配置图片预览。Sources 为一张或多图；点击缩略图进入全屏查看。
type ImagePreviewProps struct {
	Sources []ui.ImageSource
	// ThumbWidth/ThumbHeight 是缩略图尺寸；0 使用默认 96。
	ThumbWidth, ThumbHeight float32
	// Alt 是无障碍名前缀；空时使用 "Image"。
	Alt string
	// Gap 是多图之间的间距；0 使用默认 6。
	Gap float32
}

// previewAnim 是全屏查看器的入场动画。
var previewAnim = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1)}

// ImagePreview 渲染缩略图，点击后以全屏遮罩查看原图，支持多图翻页、Esc 关闭。
// 调用前需 c.Key("image-preview") 给予稳定身份。
func ImagePreview(c *ui.Context, p ImagePreviewProps) ui.Element {
	if len(p.Sources) == 0 {
		return ui.Box(c).Size(0, 0)
	}
	t := c.Theme()
	tw := orDefault(p.ThumbWidth, 96)
	th := orDefault(p.ThumbHeight, 96)
	alt := orDefaultStr(p.Alt, "Image")
	row := ui.Row(c).Gap(orDefault(p.Gap, 6)).AlignItems(ui.Start).Wrap().Shrink(0)
	view := ui.Local(row, "ip-view", func() int { return -1 })
	row.Children(func() {
		for i := range p.Sources {
			idx := i
			btn := ui.ButtonBase(c.Key(idx)).Label(alt+" "+itoaIdx(i+1)).
				Tooltip(alt).Size(tw, th).Radius(t.Radius).Clip()
			btn.Children(func() {
				ui.Image(c, p.Sources[idx]).Fill()
			})
			if btn.Clicked() {
				*view = idx
			}
		}
	})
	if *view >= 0 && *view < len(p.Sources) {
		ui.Overlay(c, func() { imageViewer(c, t, view, p.Sources, alt) })
	}
	return row
}

// imageViewer 绘制全屏查看遮罩：淡入背景、居中原图、翻页与关闭。
func imageViewer(c *ui.Context, t *ui.Theme, view *int, srcs []ui.ImageSource, alt string) {
	holder := ui.Box(c).Absolute().Size(0, 0)
	shown := holder.AnimateTo("shown", 1, previewAnim)
	// 遮罩背景，点击关闭（仅点空白处，图片自身挡住中心）。
	ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
		Background(ui.RGB(0, 0, 0).Alpha(0.8 * shown)).
		OnClick(func() { *view = -1 })
	frame := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
		Role(ui.RoleDialog).Label(alt).Opacity(shown)
	frame.Children(func() {
		ui.Image(c, srcs[*view]).Grow(1).Shrink(1).MaxWidthPercent(92).MaxHeightPercent(92).
			AlignSelf(ui.Center)
		// 关闭按钮。
		closeBtn := ui.ButtonBase(c).Label("Close").Tooltip("Close").Absolute().
			Top(16).Right(16).Size(32, 32).Radius(16).
			Background(t.Text.Alpha(0.15)).TextColor(t.Background)
		closeBtn.Children(func() { ui.Icon(c, lucide.X()).Size(20, 20) })
		if closeBtn.Clicked() {
			*view = -1
		}
		if len(srcs) > 1 {
			if navBtn(c, t, "Previous", lucide.ChevronLeft()).Clicked() {
				*view = (*view - 1 + len(srcs)) % len(srcs)
			}
			if navBtn(c, t, "Next", lucide.ChevronRight()).Clicked() {
				*view = (*view + 1) % len(srcs)
			}
		}
		if frame.OverlayShortcut(0, ui.KeyEscape) {
			*view = -1
		}
	})
}

// navBtn 在全屏查看器左右各放一个翻页按钮。
func navBtn(c *ui.Context, t *ui.Theme, label string, icon *ui.SVG) ui.Element {
	side := float32(16)
	btn := ui.ButtonBase(c).Label(label).Tooltip(label).Absolute().
		Size(40, 40).Radius(20).Background(t.Text.Alpha(0.15)).TextColor(t.Background)
	if label == "Previous" {
		btn.Left(side).Top(0).Bottom(0).AlignSelf(ui.Center)
	} else {
		btn.Right(side).Top(0).Bottom(0).AlignSelf(ui.Center)
	}
	btn.Children(func() { ui.Icon(c, icon).Size(24, 24) })
	return btn
}

// itoaIdx 是零依赖的小整数转字符串，供无障碍名拼接使用。
func itoaIdx(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
