// colors.go 是从这一帧的 ui.Theme 派生出的语义色层：组件用它代替散落的
// t.Text.Alpha(0.07)、ui.RGB(0,0,0).Alpha(0.35) 之类的临时值，
// 让「同一个含义」在库里只有一个来源。每次现算，不缓存，
// 因此明暗、系统强调色与高对比度变化即时生效。
package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Colors 是语义色集合，字段命名对齐常见设计系统（shadcn / coss）。
type Colors struct {
	Background style.Color
	Foreground style.Color

	// Surface 是控件与卡片的面（原生控件也画它），SurfaceFg 是其上的文字；
	// Popover 是浮层、菜单与对话框的干净面板。
	Surface   style.Color
	SurfaceFg style.Color
	Card      style.Color
	CardFg    style.Color
	Popover   style.Color
	PopoverFg style.Color

	// Muted 是弱填充（轨道、占位底），MutedForeground 是次要文字。
	Muted           style.Color
	MutedForeground style.Color

	// Subtle 一族是中性交互底：静止、悬停、按下；Selected 是选中行/项；
	// SurfaceHover、SurfacePressed 跟随原生控件的面。
	Subtle         style.Color
	SubtleHover    style.Color
	SubtlePress    style.Color
	Selected       style.Color
	SurfaceHover   style.Color
	SurfacePressed style.Color

	Border       style.Color
	BorderStrong style.Color
	Input        style.Color

	Primary      style.Color
	PrimaryFg    style.Color
	PrimaryHover style.Color
	// PrimaryPress 是按住时的主色；原生主题只有 Accent 一族给了三档，
	// 其余色相要自己推（见 components 的 contrastUp）。
	PrimaryPress style.Color
	Secondary    style.Color
	SecondaryFg  style.Color
	// Accent 与 Primary 同源：本库把主题的强调色当作主色用，
	// 保留两个名字只为与既有调用和常见设计系统对齐。
	Accent   style.Color
	AccentFg style.Color

	Success   style.Color
	SuccessFg style.Color
	Warning   style.Color
	WarningFg style.Color
	Danger    style.Color
	DangerFg  style.Color
	// Info 是「提示」那一档，用主题的强调色充当（ui.Theme 没有 Info）。
	Info   style.Color
	InfoFg style.Color

	Ring      style.Color
	Selection style.Color

	// Backdrop 是模态遮罩；BackdropMedia 是看图、看视频那种压暗整幅画面的遮罩。
	Backdrop      style.Color
	BackdropMedia style.Color
	Scrollbar     style.Color
	Inverse       style.Color
	InverseFg     style.Color
	Link          style.Color
}

// Palette 从 c.Theme() 派生语义色。基色能直接映射的就映射，缺的
// （Subtle、BorderStrong、软底一族）用现有色相按 alpha 合成出来，
// 不引入与主题脱节的固定值。
//
// 它读的是装配轮那一份主题，不订阅：拿到的颜色是普通值，写进样式后就固定了，
// 宿主装了新主题要把这一块重画一轮才会重新问（shell 的 Theme 钩子已经代劳）。
// 不想重画的子树走 s.Palette.*：那是 token，MyGo 在绘制时解，自己跟主题。
func Palette() Colors {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if t == nil {
		t = ui.LightTheme()
	}
	return PaletteOf(t)
}

// PaletteOf 是 Palette 的无上下文版：宿主把主题接在手里而非在一帧构建里
// （导出颜色、在测试里算一个地面墨色、为尚未建窗的主题预算对比度）时用它。
func PaletteOf(t *ui.Theme) Colors {
	fx := Effects()
	ink := t.Text
	// 浮层要干净：浅色下用页面底色（比控件面更亮），深色下把控件面抬向纸一档。
	popover := t.Background
	if t.Dark {
		popover = RaiseFace.Mix(t.Surface, white, true)
	}
	inverse, inverseFg := t.Inverse, t.InverseText
	if inverse == style.Transparent {
		inverse = ink
	}
	if inverseFg == style.Transparent {
		inverseFg = t.Background
	}
	// Muted 是实底（背景朝墨色推一档），弱文字要在这层淡底上仍然读得清：
	// 主题的 TextMuted 是对着 Background 调的，放在 Muted 上常常差一口气。
	muted := SoftFill.Mix(t.Background, ink, t.Dark)
	return Colors{
		Background: t.Background,
		Foreground: ink,

		Surface:   t.Surface,
		SurfaceFg: ink,
		Card:      t.Surface,
		CardFg:    ink,
		Popover:   popover,
		PopoverFg: ink,

		Muted:           muted,
		MutedForeground: readableInk(t.TextMuted, muted, ink, t.Dark),
		Subtle:          ink.Alpha(fx.SubtleAlpha),
		SubtleHover:     ink.Alpha(fx.SubtleHoverAlpha),
		SubtlePress:     ink.Alpha(fx.SubtlePressAlpha),
		Selected:        t.Accent.Alpha(fx.SelectedAlpha),
		SurfaceHover:    t.SurfaceHover,
		SurfacePressed:  t.SurfacePressed,

		Border:       t.Border,
		BorderStrong: StrongLine.Mix(t.Border, ink, t.Dark),
		Input:        t.Border,

		Primary:      t.Accent,
		PrimaryFg:    t.AccentText,
		PrimaryHover: t.AccentHover,
		PrimaryPress: t.AccentPressed,
		Secondary:    t.SurfaceHover,
		SecondaryFg:  ink,
		Accent:       t.Accent,
		AccentFg:     t.AccentText,

		Success:   t.Success,
		SuccessFg: contrastFg(t.Success),
		Warning:   t.Warning,
		WarningFg: contrastFg(t.Warning),
		Danger:    t.Danger,
		DangerFg:  contrastFg(t.Danger),
		Info:      t.Accent,
		InfoFg:    t.AccentText,

		Ring:      t.Focus,
		Selection: t.Selection,
		Backdrop:  style.RGB(0, 0, 0).Alpha(fx.BackdropOpacity),
		// 压暗整幅画面时深色主题不必那么狠，否则与背景分不开。
		BackdropMedia: style.RGB(0, 0, 0).Alpha(fx.BackdropOpacityMedia),
		Scrollbar:     t.Scrollbar,
		Inverse:       inverse,
		InverseFg:     inverseFg,
		Link:          t.Accent,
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

// Solid 返回某状态的（实底, 实底上的文字）：用于状态点、徽标计数这种
// 要「一眼看到」的地方。
func (col Colors) Solid(s Status) (bg, fg style.Color) {
	switch s {
	case StatusSuccess:
		return col.Success, col.SuccessFg
	case StatusWarning:
		return col.Warning, col.WarningFg
	case StatusDanger:
		return col.Danger, col.DangerFg
	case StatusInfo:
		return col.Primary, col.PrimaryFg
	default:
		return col.Muted, col.MutedForeground
	}
}

// StatusColors 返回某状态的（软底, 前景）：底色是该状态色压到背景上的一层
// 淡色，前景是同色系、在淡底上仍然可读的颜色（对比 ≥ 4.5）。
// Badge、Alert 这类「说明发生了什么」的面板用它，而不是整块实色。
func (col Colors) StatusColors(s Status) (bg, fg style.Color) {
	switch s {
	case StatusSuccess:
		return col.Tint(col.Success)
	case StatusWarning:
		return col.Tint(col.Warning)
	case StatusDanger:
		return col.Tint(col.Danger)
	case StatusInfo:
		return col.Tint(col.Primary)
	default:
		return col.Muted, col.MutedForeground
	}
}

// Tint 把任意颜色按软底份额压到 Background 上，并给出它上面可读的前景：
// 原色太淡就往正文色推，直到对比足够。
func (col Colors) Tint(color style.Color) (bg, fg style.Color) {
	fx := Effects()
	share := fx.SoftAlpha
	if col.isDark() {
		share = fx.SoftAlphaDark
	}
	bg = color.Alpha(share)
	return bg, readableInk(color, bg.Over(col.Background), col.Foreground, col.isDark())
}

// readableInk 把 fg 朝 ink 推进，直到它在实底 bg 上达到正文对比度（4.5）；
// 推不出来就用 ink，宁可少一点色相也不交出一个读不清的文字色。
// bg 必须是合成后的实底：半透明色直接量对比度会得到虚高的数字。
// 推进走 Oklab（见 blend.go）：伽马空间里前几轮就把对比耗光，剩下的轮次白跑。
func readableInk(fg, bg, ink style.Color, dark bool) style.Color {
	for range 6 {
		if contrast(fg, bg) >= 4.5 {
			return fg
		}
		fg = NudgeInk.Mix(fg, ink, dark)
	}
	return ink
}

// isDark 报告这组语义色属于深色主题：用背景亮度判断，不必再要 Context。
func (col Colors) isDark() bool { return relativeLuminance(col.Background) < .35 }

// contrast 返回两个颜色的 WCAG 对比度。
func contrast(a, b style.Color) float64 {
	l1, l2 := relativeLuminance(a), relativeLuminance(b)
	return (max(l1, l2) + .05) / (min(l1, l2) + .05)
}
