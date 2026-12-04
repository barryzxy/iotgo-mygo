package components

// button.go 是本库最基本的动作件。不从 ui.Button 出发（它带的是主题自己的
// 那套样子），而是从 ui.ButtonBase 起：底色、圆角、悬停与按下全部走 theme 的
// token，这样「主按钮」「危险按钮」在八个应用里长得一样，改一处就够了。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// ButtonVariant 是按钮的视觉档位。选哪一档说的是「这个动作有多重要、
// 多有破坏性」，不是配色偏好，所以一个视图里 ButtonPrimary 只应有一个。
type ButtonVariant uint8

const (
	// ButtonPrimary 是实心主行动按钮（保存、连接、确定）。
	ButtonPrimary ButtonVariant = iota
	// ButtonSecondary 是中性实底按钮，与主按钮并列的次要动作。
	ButtonSecondary
	// ButtonOutline 是描边按钮，适合工具条里成组排列的动作。
	ButtonOutline
	// ButtonGhost 静止时没有底色，悬停才浮现，最不抢眼。
	ButtonGhost
	// ButtonDanger 是实心危险按钮（删除、断开）。除颜色外还靠
	// 文字与确认流程表达风险，不允许只换个图标颜色。
	ButtonDanger
	// ButtonLink 像超链接：无底无边框，悬停出下划线。
	ButtonLink
)

// ButtonProps 配置 Button 与 IconButton，零值即常用档（主按钮、中尺寸）。
type ButtonProps struct {
	// Variant 是视觉档位。
	Variant ButtonVariant
	// Size 是尺寸档；零值 theme.SizeDefault 等同 theme.SizeMD。
	Size theme.Size
	// Icon 是前置图标；Loading 为 true 时被转圈顶替。
	Icon *ui.SVG
	// Trailing 是后置图标（下拉箭头、进入箭头）。
	Trailing *ui.SVG
	// Loading 显示进行中指示并吃掉点击，用于等待网络或串口回包的按钮。
	Loading bool
	// Disabled 禁止交互；置灰但仍保留 tooltip，好让用户知道为什么不能点。
	Disabled bool
	// Block 让按钮撑满父容器宽度（工具条以外的整宽动作）。
	Block bool
	// Tip 是 tooltip 文字；空时用 label。无障碍名一律用 label，
	// 因为宿主把 T() 的结果传进来，库自己不猜译文。
	Tip string
	// OnClick 在被点击时调用。也可以不用它，直接检查返回元素的 Clicked()。
	OnClick func()
}

// Button 绘制一个按钮并返回它的元素，用 .Clicked() 读取本轮是否被点。
//
// 悬停与按下的底色用 AnimateColor 过渡（theme.Fade 带 NonMotion，
// 因此「减少动效」时颜色仍然淡入淡出，只有位移被系统掐掉）。
// 焦点环由 MyGo 自己画（ButtonBase 可聚焦），这里不再叠一圈自绘描边。
//
// 调用前需 c.Key 给予稳定身份：按钮自己的状态（底色动画）挂在元素上，
// 同一父容器里多个按钮时由父的 key 区分。
func Button(c *ui.Context, label string, p ButtonProps) ui.Element {
	return drawButton(c, label, p, false)
}

// IconButton 绘制一个正方形的纯图标按钮。label 是它唯一的说明，
// 因此不能为空：读屏、tooltip 与悬停提示全靠它（缺了就是图标裸奔）。
//
// 图标语义必须唯一稳定：橡皮擦（清空当前显示）与垃圾桶（删除已存条目）
// 是两个按钮，不能共用一个图标，也不能只靠颜色区分危险动作。
func IconButton(c *ui.Context, icon *ui.SVG, label string, p ButtonProps) ui.Element {
	if icon == nil {
		panic("components.IconButton: icon must not be nil")
	}
	if label == "" {
		panic("components.IconButton: label must not be empty")
	}
	p.Icon = icon
	return drawButton(c, label, p, true)
}

// drawButton 是两种按钮的共同实现。square 为 true 时按高度定宽、去掉横向内边距。
func drawButton(c *ui.Context, label string, p ButtonProps, square bool) ui.Element {
	pal := theme.Palette(c)
	skin := skinOf(pal, p.Variant)
	// 图标按钮用 theme.Icon 的档位当字形大小：方形里没有文字占位，
	// 图标要自己撑起视觉重心；带文字的按钮用更小一号，免得压过标签。
	glyph := theme.Icon(c, p.Size)
	h := theme.Height(c, theme.ShapeButton, p.Size)

	btn := ui.ButtonBase(c).
		Label(label).Tooltip(orDefaultStr(p.Tip, label)).
		MinHeight(h).AlignItems(ui.Center).Justify(ui.Center).
		Radius(theme.Radius(c, theme.RadiusMd)).
		FontWeight(500).Clip()
	if square {
		btn.Size(h, h).Padding(0)
	} else {
		pad := buttonPad(c, p.Size)
		btn.Padding(0, pad).Gap(theme.Space(c, 1.5))
	}
	if p.Block && !square {
		btn.Grow(1).MinWidth(0)
	} else {
		btn.Shrink(0)
	}

	// 禁用态不跟随悬停：指针停在上面也不该变亮，否则看起来像能点。
	// 危险与主色按钮禁用时仍保留自身颜色，只降不透明度，形状不变。
	hovered, pressed := false, false
	if !p.Disabled {
		hovered, pressed = btn.Hovered(), btn.Pressed()
		btn.Cursor(ui.CursorPointer)
	}
	want := skin.Bg
	switch {
	case pressed:
		want = skin.BgPress
	case hovered:
		want = skin.BgHover
	}
	bg := btn.AnimateColor("bg", want, theme.Fade(theme.MotionState))
	fg := skin.Fg
	if p.Variant == ButtonLink && hovered {
		fg = skin.FgHover
	}
	btn.Background(bg).TextColor(fg).Disabled(p.Disabled || p.Loading)
	if p.Disabled {
		btn.Opacity(.5)
	}
	if skin.Border != ui.Transparent {
		btn.Border(theme.Edge(c), skin.Border)
	}

	btn.Children(func() {
		switch {
		case p.Loading:
			// Spinner 的高度等于字号，所以用 FontSize 而不是 Size 调它。
			ui.Spinner(c).FontSize(glyph).TextColor(fg)
		case p.Icon != nil:
			ui.Icon(c, p.Icon).Size(glyph, glyph).TextColor(fg).Shrink(0)
		}
		// 方形按钮不画标签：label 已经挂在 Label()/Tooltip() 上做无障碍名，
		// 再画进 Size(h,h) 里会被 Clip 裁掉一半，还把图标挤离中心。
		if label != "" && !square {
			txt := ui.Text(c, label).FontSize(theme.FontSize(c, 1)).SingleLine().
				Grow(0).Shrink(1)
			// 链接档位靠下划线表达可点，悬停时加上；其他档位不下划线。
			if p.Variant == ButtonLink && hovered {
				txt.Underline()
			}
		}
		if p.Trailing != nil && !p.Loading {
			ui.Icon(c, p.Trailing).Size(glyph, glyph).TextColor(fg).Shrink(0)
		}
	})

	if btn.Clicked() && p.OnClick != nil {
		p.OnClick()
	}
	return btn
}

// buttonPad 返回按钮的横向内边距（DIP，已按间距密度缩放）。
// 纵向不写死：靠 MinHeight 与 AlignItems 居中，字号变大时不会被夹住。
func buttonPad(c *ui.Context, size theme.Size) float32 {
	switch size {
	case theme.SizeXS:
		return theme.Space(c, 1.5)
	case theme.SizeSM:
		return theme.Space(c, 2)
	default:
		return theme.Space(c, 3)
	}
}

// buttonSkin 是一个按钮本轮该用的（底色三档、文字两档、边框）。
// 把三档集中在这里，是为了让 Button 里只剩「取哪一档」的判断，
// 不散落 Alpha 与 Mix 的数字。
type buttonSkin struct {
	Bg, BgHover, BgPress ui.Color
	Fg, FgHover          ui.Color
	// Border 为全透明时不描边（实心与幽灵、链接档位）。
	Border ui.Color
}

// skinOf 按档位取色。实心档用主题的 Accent 三档；中性与危险档只有 Accent
// 备好了 hover/pressed，其余一律用 contrastUp 朝墨色推，因此深浅两套主题
// 都是「离底色更远」，而不是一个变亮一个变暗。
func skinOf(pal theme.Colors, v ButtonVariant) buttonSkin {
	switch v {
	case ButtonPrimary:
		return buttonSkin{Bg: pal.Primary, BgHover: pal.PrimaryHover, BgPress: pal.PrimaryPress, Fg: pal.PrimaryFg}
	case ButtonDanger:
		return buttonSkin{
			Bg: pal.Danger, Fg: pal.DangerFg,
			BgHover: contrastUp(pal.Danger, pal.Foreground, .08),
			BgPress: contrastUp(pal.Danger, pal.Foreground, .16),
		}
	case ButtonOutline:
		return buttonSkin{
			Bg: ui.Transparent, BgHover: pal.SubtleHover, BgPress: pal.SubtlePress,
			Fg: pal.Foreground, Border: pal.Input,
		}
	case ButtonGhost:
		return buttonSkin{Bg: ui.Transparent, BgHover: pal.SubtleHover, BgPress: pal.SubtlePress, Fg: pal.Foreground}
	case ButtonLink:
		return buttonSkin{
			Bg: ui.Transparent, BgHover: ui.Transparent, BgPress: ui.Transparent,
			Fg: pal.Link, FgHover: pal.PrimaryHover,
		}
	default: // ButtonSecondary
		return buttonSkin{
			Bg: pal.Muted, Fg: pal.Foreground,
			BgHover: contrastUp(pal.Muted, pal.Foreground, .06),
			BgPress: contrastUp(pal.Muted, pal.Foreground, .12),
		}
	}
}

// contrastUp 把一个颜色朝主题墨色推 amount：浅色下变暗，深色下变亮，
// 两种主题里都让它跟页面底色拉大距离——悬停要「更响」，而不是换个色相。
func contrastUp(color, ink ui.Color, amount float32) ui.Color {
	return color.Mix(ink, amount)
}
