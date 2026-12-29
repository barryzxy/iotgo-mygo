// tokens.go 把发布中的设计语言与这一帧的 ui.Theme 合起来：颜色、字号、
// 间距仍取自 c.Theme()（因此跟随系统明暗与文字缩放），而度量、圆角、字阶
// 由语言给出参考值再按字号缩放。组件读这些访问器，不散写像素与透明度。
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextScale 返回当前主题字号相对度量参考字号的倍数。系统放大文字、
// 或宿主把 FontSize 调大，都会体现在这里。
func TextScale() float32 {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	base := Metrics().TextBase
	if t == nil || base <= 0 {
		return 1
	}
	size := t.FontSize
	if size <= 0 {
		return 1
	}
	return size / base
}

// Scale 把一个按参考字号写的 DIP 度量换算成当前主题的 DIP。
// 用它换算文字行高、图标边长与控件高度，而不是写死像素。
func Scale(dip float32) float32 { return dip * TextScale() }

// metricScale 换算控件度量：字号缩放再乘密度倍数，
// 让高度随密度收放，而 Scale 只管字号（供行高、线宽用）。
func metricScale() float32 { return TextScale() * densityFactor() }

// SansFont 返回正文字体栈；未配置时留空，让 MyGo 用系统的 UI 字体。
func SansFont() string { return Typography().Sans }

// HeadingFont 返回标题字体栈，没有单独配置时与正文同族。
func HeadingFont() string {
	if h := Typography().Heading; h != "" {
		return h
	}
	return Typography().Sans
}

// MonoFont 返回等宽字体栈；配置里没有通用等宽名时补上，
// 以免某个自定义族缺字时代码文字退化成比例字体。
func MonoFont() string {
	mono := Typography().Mono
	if mono == "" {
		return "monospace"
	}
	return mono
}

// Size 是控件的尺寸档，Button、Input、Badge、Avatar 共用同一套名字。
type Size uint8

const (
	// SizeDefault 是「没特别要求」的那一档，取值等同 SizeMD。
	// 把它排在最前，是为了让组件 Props 的零值就是常用档，
	// 而不是悄悄拿到最小的一档。
	SizeDefault Size = iota
	// SizeXS 只部分族有对应值；没有的族回落到 SizeSM。
	SizeXS
	SizeSM
	SizeMD
	SizeLG
)

// Shape 是取哪一族的高度。
type Shape uint8

const (
	ShapeButton Shape = iota
	ShapeInput
	ShapeTextarea
	ShapeRow
	ShapeChip
	ShapeBadge
	ShapeAvatar
	ShapeKbd
)

// Height 返回某族某档控件的高度（DIP，已按字号缩放）。
// 输入框、行、文本域与键盘键不分档，取该族的单一值。
func Height(shape Shape, size Size) float32 {
	m := Metrics()
	var dip float32
	switch shape {
	case ShapeInput:
		dip = m.HeightInput
	case ShapeTextarea:
		dip = m.HeightTextarea
	case ShapeRow:
		dip = m.HeightRow
	case ShapeKbd:
		dip = m.HeightKbd
	case ShapeChip:
		dip = pickSize(size, m.HeightChipSM, m.HeightChipMD, m.HeightChipLG)
	case ShapeBadge:
		dip = pickSize(size, m.HeightBadgeSM, m.HeightBadgeMD, m.HeightBadgeLG)
	case ShapeAvatar:
		dip = pickSize(size, m.HeightAvatarSM, m.HeightAvatarMD, m.HeightAvatarLG)
	default:
		dip = pickSize(size, m.HeightButtonSM, m.HeightButtonMD, m.HeightButtonLG)
	}
	if dip <= 0 {
		dip = 32
	}
	return dip * metricScale()
}

// pickSize 按档取值：XS 与 SM 同高（没有更矮的一档），SizeDefault 走中间档。
func pickSize(size Size, sm, md, lg float32) float32 {
	switch size {
	case SizeLG:
		return lg
	case SizeSM, SizeXS:
		return sm
	default:
		return md
	}
}

// Icon 返回某档图标的边长（DIP，已按字号缩放）。
func Icon(size Size) float32 {
	m := Metrics()
	dip := m.IconMD
	switch size {
	case SizeXS:
		dip = m.IconXS
	case SizeSM:
		dip = m.IconSM
	case SizeLG:
		dip = m.IconLG
	}
	if dip <= 0 {
		dip = 16
	}
	return dip * metricScale()
}

// Edge 返回一条分隔线的宽度：浅色下 1 DIP，随字号略微增长。
func Edge() float32 {
	if h := Metrics().Hairline; h > 0 {
		return Scale(h)
	}
	return 1
}

// Radii 是从圆角基准派生出的刻度。用偏移而不是倍数：基准变大时，
// 小圆角不会跟着变成大圆角。
type Radii struct{ XS, SM, MD, LG, XL, XXL, Full float32 }

// RadiiOf 返回当前帧的圆角刻度。基准取 Metrics.Radius（未设置时用
// c.Theme().Radius，再兜底 6）。
func RadiiOf() Radii {
	c := ui.Current()
	base := Metrics().Radius
	if base <= 0 {
		if t := ui.Untrack(c.Theme); t != nil && t.Radius > 0 {
			base = t.Radius
		} else {
			base = 6
		}
	}
	return Radii{
		XS: max(0, base-4), SM: max(0, base-2), MD: base, LG: base + 4,
		XL: base + 8, XXL: base + 14, Full: hugeRadius,
	}
}

// hugeRadius 配合裁剪得到胶囊与圆形；不用 inf，避免参与布局算术。
const hugeRadius = 1e4

// Inner 返回同心圆角：外角 outer、内衬 pad 的容器里，贴边那一层该用
// outer-pad。子件与父件用同一个圆角是个常见毛刺：两圈弧线不同心，
// 角落上会露出一小块直角。不小于 0：内衬比外角还大的容器里宁可方角。
func Inner(outer, pad float32) float32 { return max(outer-pad, 0) }

// InnerRadius 按当前主题的圆角基准与内衬算同心圆角，省得调用点再去
// Untrack 一次主题。基准与 Radius(RadiusMd) 同源。
func InnerRadius(pad float32) float32 { return Inner(Radius(RadiusMd), pad) }

// ResolvedStyle 是缩放好、可直接贴到元素上的排版样式。
type ResolvedStyle struct {
	Size, Line float32 // DIP：字号与行高
	Weight     int
	Tracking   float32 // DIP：Element.LetterSpacing 的取值
	Font       string  // 空表示沿用主题字体
}

// Style 返回某字阶角色在当前帧的样式。
func Style(role Role) ResolvedStyle {
	roles := Typography().Roles
	st, ok := roles[role]
	if !ok {
		st = TextStyle{Size: 14, Line: 20, Weight: WeightNormal}
	}
	size := Scale(st.Size)
	line := st.Line
	if line <= 0 {
		line = st.Size * 1.4
	}
	font := SansFont()
	if st.Mono {
		font = MonoFont()
	} else if st.Heading {
		font = HeadingFont()
	}
	return ResolvedStyle{
		Size: size, Line: Scale(line), Weight: st.Weight,
		Tracking: st.Tracking * size, Font: font,
	}
}

// Apply 把样式装到元素上：字号、字重、行高（对字号的倍数），
// 只在角色声明了字距时设置字距，字体栈非空时才设置字体。
// 1.0 里外观是 style 属性而不是元素方法，多次 Style 按顺序合并，
// 所以这里一次装好、交回宿主继续链别的属性。
// 需要跟随的调用点应把 ResolvedStyle 换成读信号的函数（s.FontSize(func() …)）。
func (rs ResolvedStyle) Apply(el ui.Element) ui.Element {
	attrs := []s.Attr{s.FontSize(rs.Size), s.FontWeight(rs.Weight)}
	if rs.Size > 0 {
		attrs = append(attrs, s.LineHeight(rs.Line/rs.Size))
	}
	if rs.Tracking != 0 {
		attrs = append(attrs, s.LetterSpacing(rs.Tracking))
	}
	if rs.Font != "" {
		attrs = append(attrs, s.Font(rs.Font))
	}
	return el.Style(attrs...)
}
