// language.go 定义设计语言：字阶、度量、动效、效果与高程。
//
// 颜色与明暗属于窗口（For/Palette 在装配时从当前窗口的主题现取，跟随系统强调色、
// 字号与高对比度），而这几类是整站一致的节奏：把它们做成一份进程级快照，
// 宿主在启动时用 Use 发布一次，组件只读快照，不在构建路径上重算派生值。
// 参考实现见 mygoui（MIT）的 theme/theme.go、language.go。
package theme

import (
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Language 是一套完整的设计语言：值类型，改完用 Use 发布。
type Language struct {
	Typography TypeTokens
	Metrics    MetricTokens
	Motion     MotionTokens
	Effects    EffectTokens
	Elevation  Elevation
}

// TypeTokens 是字体栈与字阶角色。Sans 为空时用系统 UI 字体；
// MyGo 认识 family list 里的通用名（system-ui、monospace、serif）。
type TypeTokens struct {
	// Sans 是正文字体栈，Heading 是标题字体栈（空则跟随 Sans），
	// Mono 是等宽字体栈（默认 monospace，代码与数字用它）。
	Sans, Heading, Mono string
	// Roles 是未缩放的字阶角色，以 RoleBody 为基准；Style 按主题字号缩放它们。
	Roles map[Role]TextStyle
}

// TextStyle 描述一个未缩放的排版角色。Size/Line 是 DIP，
// Line 为 0 时按 Size×1.4 估算；Tracking 是字号比例的字距（负值收紧），
// Apply 时换算成 LetterSpacing 的 DIP。
type TextStyle struct {
	Size, Line float32
	Weight     int
	Tracking   float32
	Mono       bool
	Heading    bool
}

// Role 是字阶角色的名字，对齐 Tailwind/coss 的 text-* 与 heading-*。
type Role uint8

const (
	RoleBody Role = iota
	RoleSM
	RoleXS
	RoleLG
	RoleXL
	RoleH1
	RoleH2
	RoleH3
	RoleH4
	RoleH5
	RoleH6
	RoleCode
	RoleLabel
	RoleHelp
)

// 字重直接给 Element.FontWeight。
const (
	WeightNormal   = 400
	WeightMedium   = 500
	WeightSemibold = 600
	WeightBold     = 700
)

// TrackingTight 是标题常用的收紧字距（-0.025em）。
const TrackingTight = -0.025

// MetricTokens 是控件度量。数值是 DIP，Scale 会按主题字号把它们一起缩放。
type MetricTokens struct {
	// TextBase 是度量的参考字号（桌面默认 14）；主题的 FontSize 与它之比
	// 就是 Scale 的倍数，因此放大字号时控件跟着文字长高。
	TextBase float32
	// Radius 是圆角基准；<=0 时跟随 c.Theme().Radius。
	Radius float32
	// Density 是控件纵向密度档：只缩放高度与间距，不动字号。
	Density Density
	// SpacingBase 是密度换算所用的间距参考（DIP），<=0 时按 MyGo 默认的 4。
	SpacingBase float32

	// 控件高度。
	HeightButtonSM, HeightButtonMD, HeightButtonLG    float32
	HeightInput, HeightTextarea, HeightRow, HeightKbd float32
	HeightChipSM, HeightChipMD, HeightChipLG          float32
	HeightBadgeSM, HeightBadgeMD, HeightBadgeLG       float32
	HeightAvatarSM, HeightAvatarMD, HeightAvatarLG    float32

	// IconXS..LG 是图标边长；Hairline 是分隔线在缩放后的取值。
	// 间距密度继续用 ui.Theme.Spacing：原生控件与本库都读它，不再另设一份。
	IconXS, IconSM, IconMD, IconLG float32
	Hairline                       float32
}

// MotionKind 是一类变化的名字；组件按时长归类，而不是各自挑毫秒数。
type MotionKind uint8

const (
	// MotionState 是控件原地换态：填充、边框、墨色淡入，勾画法。
	MotionState MotionKind = iota
	// MotionReveal 是内容展开收起：折叠面板、指示条移到另一项。
	MotionReveal
	// MotionShift 是行/页签为被拖动的那一个让位。
	MotionShift
	// MotionRoll 是数字翻滚。
	MotionRoll
	// MotionPage 是整页滑到下一页。
	MotionPage
	// MotionPopup 是锚定浮层与下拉出现、离开。
	MotionPopup
	// MotionDialog 是对话框、模态与其遮罩。
	MotionDialog
	// MotionDrawer 是抽屉、边缘面板滑入。
	MotionDrawer
	// MotionResize 是面板、侧栏的尺寸变化。
	MotionResize
)

// MotionTokens 是组件共享的时长与曲线。设为 0 的时长表示立刻到位，
// 读取时会变成 instant（MyGo 能动画的最短时长），好让每个读者都落在
// 变化之后的那一帧；Use 拒绝负值。
type MotionTokens struct {
	State, Reveal, Shift, Roll, Page, Popup, Dialog, Drawer, Resize time.Duration

	// Ease 是没有别的曲线时的默认：减速停入新状态。
	Ease ui.Easing
	// EaseTravel 是「在两处静止之间移动」的曲线：指示条、对话框、高亮。
	EaseTravel ui.Easing
	// EaseResize 是尺寸变化的曲线。
	EaseResize ui.Easing
	// EaseDrawer 是抽屉族的曲线。
	EaseDrawer ui.Easing
	// EaseExit 是离开动画的曲线（先慢后快，更快消失）。
	EaseExit ui.Easing
}

// EffectTokens 是多个组件共享的效果参数。
type EffectTokens struct {
	// PopupScale 是浮层/宽对话框进入时的缩放。
	PopupScale float32
	// BackdropOpacity 是模态遮罩的不透明度，BackdropOpacityMedia 给看图这类
	// 需要压暗整幅画面的场景。
	BackdropOpacity, BackdropOpacityMedia float32
	// FadeEdge 是裁切内容淡出的深度（DIP）。
	FadeEdge float32
	// SpinnerPeriod 是转一圈的时长，SweepPeriod 是不确定进度条扫过一遍的时长，
	// SweepBand 是扫光带占轨道的比例（0~1）。两者设为 0 时 Use 补齐内置值，
	// 因为组件会除以它们。
	SpinnerPeriod, SweepPeriod time.Duration
	SweepBand                  float32
	// LoadingDelay 让区域的加载指示等一下：比它更早结束的加载不显示指示。
	// RefreshOpacity 是内容刷新时的不透明度。
	LoadingDelay   time.Duration
	RefreshOpacity float32
	// ShimmerPeriod 是骨架屏微光一圈的时长（<=0 保持静止），
	// ShimmerPeak/ShimmerPeakDark 是微光带把占位色向白混合的幅度。
	ShimmerPeriod                time.Duration
	ShimmerPeak, ShimmerPeakDark float32
	// ThumbPressScale 是滑块拇指按住时相对静止尺寸的放大倍数。
	ThumbPressScale float32
	// HoverKeep 是指针悬停时保留的自身不透明度份额（0.9 即加深一成）。
	HoverKeep float32
	// SoftAlpha 是状态色做软底时的不透明度，明暗分开：暗色底下同样的
	// 透明度看起来更淡，因此需要更高的份额。
	SoftAlpha, SoftAlphaDark float32
	// SubtleAlpha 系列是中性弱填充的份额：静止、悬停、按下、选中。
	SubtleAlpha, SubtleHoverAlpha, SubtlePressAlpha, SelectedAlpha float32
	// Material 是表面材质：浮起用投影表达层级，平面去掉外投影只留描边/内缘。
	Material Material
}

// Elevation 是分层次的投影：卡片/静态面、描边控件、浮层、气泡。
type Elevation struct {
	Resting, Field, Overlay, Tooltip, Panel Shadows
}

// Shadows 是一组投影层，从低到高；按明暗分开。
type Shadows struct {
	Light, Dark []Shadow
}

// Shadow 是一层投影。Inset 为真时是内阴影（Element.InsetShadow）。
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              style.Color
	Inset              bool
}

// instant 是 MyGo 能动画的最短时长：0 会选它自己的默认弹簧。
const instant = time.Nanosecond

// Default 返回内置的设计语言；调用方拥有返回值。
func Default() Language {
	body := func(size, line float32) TextStyle {
		return TextStyle{Size: size, Line: line, Weight: WeightNormal}
	}
	heading := func(size, line float32) TextStyle {
		return TextStyle{Size: size, Line: line, Weight: WeightSemibold, Tracking: TrackingTight, Heading: true}
	}
	return Language{
		Typography: TypeTokens{
			Mono: "monospace",
			Roles: map[Role]TextStyle{
				RoleXS:    body(12, 16),
				RoleSM:    body(13, 20),
				RoleBody:  body(14, 20),
				RoleLG:    body(16, 24),
				RoleXL:    body(18, 28),
				RoleH1:    heading(28, 36),
				RoleH2:    heading(24, 32),
				RoleH3:    heading(20, 28),
				RoleH4:    heading(18, 24),
				RoleH5:    heading(16, 24),
				RoleH6:    heading(14, 20),
				RoleCode:  TextStyle{Size: 13, Line: 20, Weight: WeightNormal, Mono: true},
				RoleLabel: TextStyle{Size: 13, Line: 18, Weight: WeightMedium},
				RoleHelp:  body(12, 16),
			},
		},
		Metrics: MetricTokens{
			TextBase:       14,
			SpacingBase:    4,
			Density:        DensityDefault,
			HeightButtonSM: 28, HeightButtonMD: 32, HeightButtonLG: 36,
			HeightInput: 32, HeightTextarea: 64, HeightRow: 36, HeightKbd: 20,
			HeightChipSM: 20, HeightChipMD: 24, HeightChipLG: 28,
			HeightBadgeSM: 16, HeightBadgeMD: 18, HeightBadgeLG: 22,
			HeightAvatarSM: 24, HeightAvatarMD: 32, HeightAvatarLG: 40,
			IconXS: 12, IconSM: 14, IconMD: 16, IconLG: 20, Hairline: 1,
		},
		Motion: MotionTokens{
			State: 150 * time.Millisecond, Reveal: 200 * time.Millisecond,
			Shift: 150 * time.Millisecond, Roll: 300 * time.Millisecond,
			Page: 250 * time.Millisecond, Popup: 180 * time.Millisecond,
			Dialog: 200 * time.Millisecond, Drawer: 260 * time.Millisecond,
			Resize: 300 * time.Millisecond,
			// 曲线按家族固定：减速停入、往返、让位、抽屉滑入、离开。
			Ease: ui.EaseOut, EaseTravel: ui.EaseInOut,
			EaseResize: ui.CubicBezier(0.22, 1, 0.36, 1),
			EaseDrawer: ui.CubicBezier(0.32, 0.72, 0, 1),
			EaseExit:   ui.CubicBezier(0.4, 0, 1, 1),
		},
		Effects: EffectTokens{
			PopupScale: 0.98, BackdropOpacity: 0.35, BackdropOpacityMedia: 0.8,
			FadeEdge: 24, SpinnerPeriod: time.Second,
			SweepPeriod: 1500 * time.Millisecond, SweepBand: 0.4,
			LoadingDelay: 150 * time.Millisecond, RefreshOpacity: 0.55,
			ShimmerPeriod: 2 * time.Second, ShimmerPeak: 0.5, ShimmerPeakDark: 0.06,
			ThumbPressScale: 1.2, HoverKeep: 0.9,
			SoftAlpha: 0.12, SoftAlphaDark: 0.2,
			SubtleAlpha: 0.05, SubtleHoverAlpha: 0.08, SubtlePressAlpha: 0.14,
			SelectedAlpha: 0.1,
		},
		Elevation: DefaultElevation(),
	}
}

// DefaultElevation 返回内置投影。抬起来的面受光于上方：内缘在浅色下是一条
// 偏暗的下缘、深色下是一条偏亮的上缘；内阴影出现在偏移的对面一侧。
//
// 每一层在明暗两档都得有外投影，只是墨色不同：同样的黑压在深色底上几乎看不
// 出来，所以深色的份额是浅色的数倍（浮层 0.45 对 0.06）。Resting 与 Field 曾只
// 给深色留一条内缘、不给抬升，于是组件宁可自己手写纯黑——那正是库里一百二十多
// 处投影不分明暗的由来。层级从低到高：Field < Resting < Tooltip < Panel < Overlay。
func DefaultElevation() Elevation {
	lightEdge := Shadow{Y: -1, Color: style.RGBA(0, 0, 0, 0.05), Inset: true}
	darkEdge := Shadow{Y: 1, Color: style.RGBA(255, 255, 255, 0.07), Inset: true}
	drop := []Shadow{{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.06)}}
	medium := []Shadow{{Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.06)}, {Y: 2, Blur: 4, Spread: -2, Color: style.RGBA(0, 0, 0, 0.06)}}
	// tall 是给浅色下的 Panel 单补的一级。它与 Tooltip 曾共用 medium，于是五层
	// 梯子在浅色里只有三级——「拖拽面板」与「气泡」看着离底一样远。深色那一级本来
	// 就由更浓的墨分开（0.40 对 0.35），不必再动。
	tall := []Shadow{{Y: 6, Blur: 10, Spread: -2, Color: style.RGBA(0, 0, 0, 0.06)}, {Y: 3, Blur: 5, Spread: -3, Color: style.RGBA(0, 0, 0, 0.06)}}
	large := []Shadow{{Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, 0.06)}, {Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, 0.06)}}
	return Elevation{
		Resting: Shadows{
			Light: append(slices.Clone(drop), lightEdge),
			Dark:  []Shadow{darkEdge, {Y: 1, Blur: 3, Color: style.RGBA(0, 0, 0, 0.32)}},
		},
		Field: Shadows{
			Light: append(slices.Clone(drop), Shadow{Y: -1, Color: style.RGBA(0, 0, 0, 0.07), Inset: true}),
			Dark:  []Shadow{darkEdge, {Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.28)}},
		},
		Overlay: Shadows{
			Light: append(slices.Clone(large), lightEdge),
			Dark:  append([]Shadow{darkEdge, {Y: 8, Blur: 20, Color: style.RGBA(0, 0, 0, 0.45)}}, large...),
		},
		Tooltip: Shadows{
			Light: append(slices.Clone(medium), lightEdge),
			Dark:  append([]Shadow{darkEdge, {Y: 3, Blur: 8, Color: style.RGBA(0, 0, 0, 0.35)}}, medium...),
		},
		Panel: Shadows{
			Light: append(slices.Clone(tall), lightEdge),
			Dark:  append([]Shadow{darkEdge, {Y: 6, Blur: 16, Color: style.RGBA(0, 0, 0, 0.4)}}, medium...),
		},
	}
}

// Use 发布 t 作为设计语言，校验过的值整体替换当前发布的内容。
// 在 UI 线程调用（通常在 App 启动、建窗之前）。
//
// 建窗之后再换档，光调它不会让任何窗口改口：发布的是一张表而不是一个信号，
// For 与 Space 读它时都不订阅。开着的那扇 shell.Frame 要跟上，得让它的 Theme
// 函数重新被问一轮——把档名读进宿主自己的信号，或在调完 Use 之后推它一下；
// 壳比对新旧主题不等才会把子树重装配，装配期算好的间距、内衬与颜色跟着换。
// 只调 c.SetTheme 不够：那批值已经写进样式里了。
//
// 只需填写在意的字段：没填的参考字号、字体栈、字阶角色与循环周期
// 会补齐内置值，其余按原样发布（想改一项又不想丢别的，用 Current 取回再改）。
// 返回错误时不发布：时长为负会让 MyGo panic，必须挡住。
func Use(t Language) error {
	if err := t.validate(); err != nil {
		return err
	}
	t = t.clone()
	builtin := Default()
	if t.Metrics.TextBase <= 0 {
		t.Metrics.TextBase = builtin.Metrics.TextBase
	}
	if t.Typography.Mono == "" {
		t.Typography.Mono = builtin.Typography.Mono
	}
	// 这两个周期会被当除数，0 就是除零；关掉微光与转圈请改组件，
	// 而不是把周期设成 0。
	if t.Effects.SpinnerPeriod <= 0 {
		t.Effects.SpinnerPeriod = builtin.Effects.SpinnerPeriod
	}
	if t.Effects.SweepPeriod <= 0 {
		t.Effects.SweepPeriod = builtin.Effects.SweepPeriod
	}
	for _, e := range []struct {
		name string
		dst  *ui.Easing
		from ui.Easing
	}{{"Motion.Ease", &t.Motion.Ease, builtin.Motion.Ease},
		{"Motion.EaseTravel", &t.Motion.EaseTravel, builtin.Motion.EaseTravel},
		{"Motion.EaseResize", &t.Motion.EaseResize, builtin.Motion.EaseResize},
		{"Motion.EaseDrawer", &t.Motion.EaseDrawer, builtin.Motion.EaseDrawer},
		{"Motion.EaseExit", &t.Motion.EaseExit, builtin.Motion.EaseExit},
	} {
		if *e.dst == nil {
			*e.dst = e.from
		}
	}
	t.Motion = t.Motion.resolved()
	if t.Typography.Roles == nil {
		t.Typography.Roles = builtin.Typography.Roles
	} else {
		// 未列出的角色回落到内置值，宿主只需覆盖它在意的那几档。
		roles := maps.Clone(builtin.Typography.Roles)
		maps.Copy(roles, t.Typography.Roles)
		t.Typography.Roles = roles
	}
	language.Store(&t)
	return nil
}

func (t Language) validate() error {
	m, fx := t.Motion, t.Effects
	for _, d := range []struct {
		name  string
		value time.Duration
	}{{"Motion.State", m.State}, {"Motion.Reveal", m.Reveal}, {"Motion.Shift", m.Shift},
		{"Motion.Roll", m.Roll}, {"Motion.Page", m.Page}, {"Motion.Popup", m.Popup},
		{"Motion.Dialog", m.Dialog}, {"Motion.Drawer", m.Drawer}, {"Motion.Resize", m.Resize},
		{"Effects.LoadingDelay", fx.LoadingDelay},
		{"Effects.SpinnerPeriod", fx.SpinnerPeriod}, {"Effects.SweepPeriod", fx.SweepPeriod},
		{"Effects.ShimmerPeriod", fx.ShimmerPeriod},
	} {
		if d.value < 0 {
			return fmt.Errorf("theme: %s 是 %v，时长不能为负", d.name, d.value)
		}
	}
	return nil
}

// resolved 是组件读到的时长：0 变成 instant。
func (m MotionTokens) resolved() MotionTokens {
	for _, d := range []*time.Duration{&m.State, &m.Reveal, &m.Shift, &m.Roll,
		&m.Page, &m.Popup, &m.Dialog, &m.Drawer, &m.Resize} {
		if *d == 0 {
			*d = instant
		}
	}
	return m
}

// clone 断开调用方持有的切片与映射。
func (t Language) clone() Language {
	for _, s := range []*Shadows{&t.Elevation.Resting, &t.Elevation.Field,
		&t.Elevation.Overlay, &t.Elevation.Tooltip, &t.Elevation.Panel} {
		s.Light = slices.Clone(s.Light)
		s.Dark = slices.Clone(s.Dark)
	}
	if t.Typography.Roles != nil {
		t.Typography.Roles = maps.Clone(t.Typography.Roles)
	}
	return t
}

var language atomic.Pointer[Language]

func init() {
	t := Default()
	t.Motion = t.Motion.resolved()
	language.Store(&t)
}

// Current 返回发布中的设计语言副本，调用方可以改动后再 Use。
func Current() Language { return language.Load().clone() }

// snap 是发布中的语言：只读，不复制（每次读都走这条路）。
func snap() *Language { return language.Load() }

// Motion 返回发布中的动效 token（时长已按 instant 归一）。
func Motion() MotionTokens { return snap().Motion }

// Effects 返回发布中的效果 token。
func Effects() EffectTokens { return snap().Effects }

// Metrics 返回发布中的度量 token。
func Metrics() MetricTokens { return snap().Metrics }

// Typography 返回发布中的字体与字阶 token。
func Typography() TypeTokens { return snap().Typography }
