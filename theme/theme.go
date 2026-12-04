// Package theme 提供供 Onevra shell 安装的主题，不在视图内调用 SetTheme。
//
//	Theme: func(c *ui.Context) *ui.Theme {
//		return theme.For(c, theme.Options{Accent: &model.accent})
//	},
//
// 明暗、字体缩放和高对比度继续由 MyGo 与 Onevra 管理；不持有全局主题状态。
package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/theme"
)

// Options 只控制通用外观；Accent 为 nil 时保留 Onevra 原色。
// 自定义强调色必须不透明，以便准确选择可读的前景色。
// ThinScrollbars 缩细视觉滑块，但保留宽命中区域。
type Options struct {
	Accent         *ui.Color
	ThinScrollbars bool
}

// For 返回本帧独立主题，交给 shell 的 Theme 回调安装。
// 不缓存 Context，不修改全局主题，也不覆盖系统字号与高对比度选择。
func For(c *ui.Context, o Options) *ui.Theme {
	t := theme.Onevra(c)
	if o.Accent != nil {
		t = WithAccent(t, *o.Accent)
	}
	if o.ThinScrollbars {
		t.ScrollbarWidth = 2
		t.ScrollbarStyle.ThumbWidth = 2
		t.ScrollbarStyle.TrackWidth = 10
		t.ScrollbarStyle.Radius = 1
		t.ScrollbarStyle.Thumb = t.Scrollbar
		t.ScrollbarStyle.Hover = t.Scrollbar.Mix(t.Text, .25)
		t.ScrollbarStyle.Active = t.Scrollbar.Mix(t.Text, .4)
	}
	return t
}

// WithAccent 返回副本，避免一个窗口的强调色污染另一个窗口。
// 选择黑白中对比度较高的文字颜色，浅色主题上的亮强调色也保持可读。
func WithAccent(base *ui.Theme, accent ui.Color) *ui.Theme {
	if base == nil {
		panic("theme.WithAccent: base must not be nil")
	}
	if accent.A != 255 {
		panic("theme.WithAccent: accent must be opaque")
	}
	t := *base
	white, black := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
	t.Accent = accent
	if t.Dark {
		t.AccentHover = accent.Mix(white, .12)
		t.AccentPressed = accent.Mix(black, .12)
		t.Selection = accent.Alpha(.24)
		t.Focus = accent.Alpha(.8)
	} else {
		t.AccentHover = accent.Mix(black, .12)
		t.AccentPressed = accent.Mix(black, .25)
		t.Selection = accent.Alpha(.22)
		t.Focus = accent.Alpha(.55)
	}
	luminance := relativeLuminance(accent)
	if (luminance+.05)/.05 >= 1.05/(luminance+.05) {
		t.AccentText = black
	} else {
		t.AccentText = white
	}
	if base.Focus.A == 255 {
		t.Focus.A = 255
	}
	return &t
}

// relativeLuminance 使用线性化 sRGB，避免凭 RGB 均值误判饱和色亮度。
func relativeLuminance(c ui.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= .04045 {
			return value / 12.92
		}
		return math.Pow((value+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}
