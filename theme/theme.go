// Package theme 提供本库的语义 token 层：把颜色、间距、圆角、字阶和状态色
// 收敛成一组有名字的取值，组件只读这些 token，不散写硬编码色值。
//
// 主题仍由宿主（窗口根视图 / shell）每帧安装，视图内部不调用 SetTheme：
//
//	mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func(c *ui.Context) {
//		c.SetTheme(theme.For(c, theme.Options{Accent: &accent}))
//		// ... 绘制
//	})})
//
// 明暗、系统字号与高对比度继续由 MyGo 管理：For 从 c.Theme() 派生，
// 不持有全局主题状态，也不覆盖用户偏好。
package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Options 只控制通用外观；Accent 为 nil 时保留基色主题的强调色。
// 自定义强调色必须不透明，以便准确选择可读的前景色。
// ThinScrollbars 缩细视觉滑块，但保留宽命中区域。
type Options struct {
	Accent         *ui.Color
	ThinScrollbars bool
}

// For 返回本帧独立主题，交给宿主的安装点（根视图 SetTheme 或 shell 回调）。
// 从 c.Theme() 派生，因此跟随系统明暗、字号与高对比度；不缓存 Context，
// 不修改全局主题。
func For(c *ui.Context, o Options) *ui.Theme {
	base := c.Theme()
	if base == nil {
		base = ui.LightTheme()
	}
	t := *base
	if o.Accent != nil {
		t = *WithAccent(&t, *o.Accent)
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
	return &t
}

// Apply 就地把 For 的结果安装到 Context，供没有 shell 钩子的原生宿主使用。
func Apply(c *ui.Context, o Options) { c.SetTheme(For(c, o)) }

// Base 返回一套干净的基色主题，供无 Context 的场景（测试、离屏绘制）取用；
// 直接复用 MyGo 原生的明暗主题。
func Base(dark bool) *ui.Theme {
	if dark {
		return ui.DarkTheme()
	}
	return ui.LightTheme()
}

// WithAccent 返回副本，避免一个窗口的强调色污染另一个窗口。
// 选择黑白中对比度较高的文字颜色，浅色主题上的亮强调色也保持可读。
func WithAccent(base *ui.Theme, accent ui.Color) *ui.Theme {
	if base == nil {
		panic("theme.WithAccent: base must not be nil")
	}
	if accent.A != 255 {
		panic("theme.WithAccent: accent must not be transparent")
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
	t.AccentText = contrastFg(accent)
	if base.Focus.A == 255 {
		t.Focus.A = 255
	}
	return &t
}

// Colors 是从当前主题派生的一组语义色，字段命名对齐常见设计系统（shadcn/coss），
// 组件用它替代散落的 t.Text / t.Surface 取色，保证「同一含义同一变量」。
// 它每次从 c.Theme() 现算，不缓存，因此明暗与用户强调色变化即时生效。
type Colors struct {
	Background ui.Color
	Foreground ui.Color

	Card           ui.Color
	CardForeground ui.Color
	Popover        ui.Color
	PopoverFg      ui.Color

	Muted           ui.Color
	MutedForeground ui.Color
	Border          ui.Color
	Input           ui.Color

	Primary     ui.Color
	PrimaryFg   ui.Color
	Secondary   ui.Color
	SecondaryFg ui.Color
	Accent      ui.Color
	AccentFg    ui.Color

	Success   ui.Color
	SuccessFg ui.Color
	Warning   ui.Color
	WarningFg ui.Color
	Danger    ui.Color
	DangerFg  ui.Color

	Ring ui.Color
}

// Palette 从 c.Theme() 派生语义色。基色能直接映射的就映射，缺的（Muted、
// Secondary、Input）用现有色相混合出来，避免引入与主题脱节的固定值。
func Palette(c *ui.Context) Colors {
	t := c.Theme()
	if t == nil {
		t = ui.LightTheme()
	}
	fgOnSurface := contrastFg(t.Surface)
	return Colors{
		Background: t.Background,
		Foreground: t.Text,

		Card:           t.Surface,
		CardForeground: t.Text,
		Popover:        t.Surface,
		PopoverFg:      t.Text,

		Muted:           t.Background.Mix(t.Text, .06),
		MutedForeground: t.TextMuted,
		Border:          t.Border,
		Input:           t.Border,

		Primary:     t.Accent,
		PrimaryFg:   t.AccentText,
		Secondary:   t.SurfaceHover,
		SecondaryFg: fgOnSurface,
		Accent:      t.Accent,
		AccentFg:    t.AccentText,

		Success:   t.Success,
		SuccessFg: contrastFg(t.Success),
		Warning:   t.Warning,
		WarningFg: contrastFg(t.Warning),
		Danger:    t.Danger,
		DangerFg:  contrastFg(t.Danger),

		Ring: t.Focus,
	}
}

// Status 是带语义的状态档位，供 Badge、Alert、Statistic 等统一取色，
// 不靠调用方各自猜颜色。
type Status uint8

const (
	StatusNeutral Status = iota
	StatusInfo
	StatusSuccess
	StatusWarning
	StatusDanger
)

// StatusColors 返回某状态对应的（背景, 前景）组合；中性走 Muted。
func (col Colors) StatusColors(s Status) (bg, fg ui.Color) {
	switch s {
	case StatusSuccess:
		return col.Success, col.SuccessFg
	case StatusWarning:
		return col.Warning, col.WarningFg
	case StatusDanger:
		return col.Danger, col.DangerFg
	case StatusInfo:
		return col.Accent, col.AccentFg
	default:
		return col.Muted, col.MutedForeground
	}
}

// Space 返回按主题基准缩放后的间距（units 为倍数），随系统字号变化。
func Space(c *ui.Context, units float32) float32 { return c.Theme().Space(units) }

// RadiusKind 是常用圆角档位，映射到主题 Radius 的倍数，避免各组件各写像素。
type RadiusKind uint8

const (
	RadiusSm RadiusKind = iota
	RadiusMd
	RadiusLg
	RadiusFull
)

// Radius 返回某档圆角的像素值。Full 用一个足够大的值配合裁剪得到胶囊/圆形。
func Radius(c *ui.Context, kind RadiusKind) float32 {
	r := c.Theme().Radius
	if r <= 0 {
		r = 6
	}
	switch kind {
	case RadiusSm:
		return r * .66
	case RadiusMd:
		return r
	case RadiusLg:
		return r * 1.66
	default:
		return 1e4
	}
}

// FontSize 按 em 倍数返回字号（配合 ui.Element.FontSize），随主题字号缩放。
func FontSize(c *ui.Context, rem float32) float32 { return c.Theme().Rem(rem) }

// seriesPalette 是图表/色板用的分类色：一组明暗下都可分辨的色相，索引循环取用。
// 这是刻意固定的类别调色板（非主题派生），与 d3 category 同理。
var seriesPalette = []ui.Color{
	ui.RGB(59, 130, 246), // 蓝
	ui.RGB(239, 68, 68),  // 红
	ui.RGB(34, 197, 94),  // 绿
	ui.RGB(245, 158, 11), // 琥珀
	ui.RGB(139, 92, 246), // 紫
	ui.RGB(20, 184, 166), // 青
	ui.RGB(236, 72, 153), // 粉
	ui.RGB(132, 204, 22), // 黄绿
	ui.RGB(249, 115, 22), // 橙
	ui.RGB(99, 102, 241), // 靛
}

// SeriesColor 按索引返回分类色，供多序列图表与图例共用同一映射。
func SeriesColor(c *ui.Context, index int) ui.Color {
	n := len(seriesPalette)
	index %= n
	if index < 0 {
		index += n
	}
	return seriesPalette[index]
}

// contrastFg 在线性 sRGB 对比度下选黑或白，保证文字在给定底色上可读（WCAG 4.5）。
func contrastFg(bg ui.Color) ui.Color {
	white, black := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
	lum := relativeLuminance(bg)
	if (lum+.05)/.05 >= 1.05/(lum+.05) {
		return black
	}
	return white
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
