// Package theme 提供本库的 token 层：颜色按窗口从 c.Theme() 派生，
// 度量、字阶、动效、效果与投影作为一套「设计语言」在启动时发布一次。
// 组件只读这些 token，不散写硬编码的色值、毫秒数与像素。
//
// 主题仍由宿主安装，视图内部不调用 SetTheme。接 shell 的窗口把 `For` 交给
// `Theme` 钩子，外壳在装配前问一次、读到变化再问，视图里不必写安装：
//
//	shell.NewWindow(shell.WindowOptions{ // 窗口示例
//		Theme:   func() *ui.Theme { return theme.For(theme.Options{Accent: &accent}) },
//		Content: func() { /* ... 绘制 ... */ },
//	})
//
// 自己开窗的宿主在根视图装一次（`Apply` 装同一份主题是空操作）；1.0 的视图每个窗口
// 只跑一次，主题档位会变时把重装放在会重画的那一块里：
//
//	mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func() {
//		theme.Apply(theme.Options{Accent: &accent})
//		// ... 绘制
//	})})
//
// 明暗、系统字号、系统强调色与高对比度继续由 MyGo 管理：For 从 c.Theme()
// 派生，那份主题已经跟随 c.Preferences()。设计语言（theme.Use）是进程级的：
// 它不含颜色，只定节奏，因此不需要每个窗口一份。
//
// 唯一一处有意偏离：窗口失焦时强调色不褪成灰。MyGo 的基色主题把 InactiveAccent
// 定成 #71717a，引擎在窗口不是活动窗口时按褪过的这一份绘制（AppKit 那一套）；本库
// 交出去的主题把这一支钉成当前强调色，否则应用刚打开、一下都没点时整页都是灰的，
// 用户挑的那一族当场看不见（理由见 For）。
package theme

import (
	"cmp"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Options 控制装出去的主题。Accent 传 nil、FontSize 留 0、ThinScrollbars 传 false
// 是「明确要系统那一档」，会把对应字段退回基线——基线就是 MyGo 自己会装的那一份
// （theme.Base(明暗) 再按当前桌面偏好走一遍）。不这么分的话，宿主把「跟随系统主色」
// 「字号=系统」「细滚动条」切回去会看不到任何变化：不带 Base 时起点是窗口上当前那份
// 主题，而它多半就是上一轮 Apply 交出去的。其余字段（Font、Radius）留空仍按发布中的
// 设计语言取；给了 Options.Base 就以它为准，不替宿主做主。
// 自定义强调色应当不透明；A 为 0 与没传等价，都是退回系统那一支。
type Options struct {
	// Base 是显式起点，例如宿主强制了明暗（theme.Base(dark)）。
	// 留空从 c.Theme() 派生。给了 Base 仍按 c.Preferences() 跟随桌面，
	// 否则强制明暗会连同高对比与文字缩放一起丢掉。
	Base *ui.Theme
	// Accent 传 nil 是退回系统强调色，不是「别动」（口径见 Options）；给了就覆盖主色，
	// 同时重算 AccentHover/Pressed、Selection、Focus 与前景。
	Accent *s.Color
	// Family 按当前主题的明暗取该族标定过的那一支，用来替掉「一颗 hex 明暗共用」：
	// 同一个蓝在浅色页面上要 #0562ef、在近黑的底上要 #6ba3ff，否则深色主题里
	// 强调色会沉进背景。与 Accent 同时给出时 Family 优先——选族就是明确要那份
	// 明暗标定，再拿 Accent 盖回去等于把刚挑对的那一支丢掉。
	Family *AccentFamily
	// FontSize 留 0 是主动退回系统那一档（带桌面文字缩放），不是「别动」；给了就是
	// 绝对 DIP，不再随系统文字缩放变化。Radius 不同：每轮都按档位写数，无需退回。
	FontSize float32
	Radius   float32
	// Font 是字体栈，逗号分隔；MyGo 认识 system-ui、monospace 这类通用名。
	// 留 0 用设计语言里的 Sans（再空则用系统 UI 字体）。
	Font string
	// ThinScrollbars 传 false 是退回基线的粗滑块，不是「别动」：不主动退回的话，
	// 开关从开到关就看不到变化（见 For）。true 缩细视觉滑块，但保留宽命中区域。
	ThinScrollbars bool
}

// 细滑块那一组数：Thumb 2 DIP 落在 10 DIP 的命中区里，圆角跟着收到 1。
// 写成常量而不是散落在两处字面量里，是因为退回要靠认这组数（isThinScrollbar）。
const (
	thinThumb  = 2
	thinTrack  = 10
	thinRadius = 1
)

// isThinScrollbar 认得出 For 自己写下的那一组细滑块几何。颜色不比，因为
// Scrollbar 会随明暗与高对比度偏好变，而退回要的是几何。
func isThinScrollbar(t *ui.Theme) bool {
	return t.ScrollbarStyle.ThumbWidth == thinThumb &&
		t.ScrollbarStyle.TrackWidth == thinTrack &&
		t.ScrollbarStyle.Radius == thinRadius
}

// For 返回一份独立主题，交给宿主的安装点（根视图 SetTheme 或 shell 钩子）。
// 从 c.Theme() 派生，因此跟随系统明暗、字号与高对比度；没做选择的那几档退回
// 基线而不是原样留着，口径见 Options。不缓存 Context，也不写回全局主题。
func For(o Options) *ui.Theme {
	c := ui.Current()
	base := o.Base
	if base == nil {
		base = ui.Untrack(c.Theme)
		if base == nil {
			base = ui.LightTheme()
		}
	} else {
		// 自己带的基色主题没跟上桌面，这里补上：强调色、高对比、文字缩放。
		base = base.WithPreferences(ui.Untrack(c.Preferences))
	}
	t := *base
	// 基线是「这一档没做选择时该长什么样」。不带 Base 时不能拿 base 当基线——它就是窗口
	// 上当前那份主题，多半正是上一轮 Apply 交出去的，只写不回等于把「跟随系统」那几档
	// 切成了没反应。取 Base 再按当前桌面偏好走一遍，正是 MyGo 自己会装的那一份。
	// 惰性算：多数 Apply 都带着自己的强调色与字号，白分配一份主题不值。
	baseline := func() *ui.Theme {
		if o.Base != nil {
			return base // 已经并过桌面偏好，宿主要留的东西也在里面
		}
		return Base(t.Dark).WithPreferences(ui.Untrack(c.Preferences))
	}
	if o.Family != nil {
		// 明暗要读到基色主题的那一档为止：Preferences 已经并进来，宿主强制的
		// 明暗也在这里，不能改去看全局 IsDark，否则强制浅色会被深色那一支顶替。
		if accent := o.Family.Color(t.Dark); accent.A != 0 {
			t = *WithAccent(&t, accent)
		}
	} else if o.Accent != nil && o.Accent.A != 0 {
		t = *WithAccent(&t, *o.Accent)
	} else if want := baseline().Accent; t.Accent != want {
		// 没挑色也没挑族 = 要系统那一支。系统没给主色时 want 就是基色主题那支蓝，
		// 与窗口自己的默认一致；WithAccent 收 A==0 是空操作，不会把颜色洗掉。
		t = *WithAccent(&t, want)
	}
	// 失焦不褪色：MyGo 的明暗基色主题都把 InactiveAccent 定成 #71717a 那支灰，窗口不是
	// 活动窗口时引擎整个按褪过的这一份绘制（ui/windowstate.go drawnTheme）。于是应用刚
	// 打开、一下都没点时主按钮、开关、页签选中态与 rail 图标全是一片灰，挑的那一族当场
	// 看不见——上面三条分支里只有 WithAccent 被走过的那几条会把这一支带走，没做选择且
	// 当前已是系统那一支时基色还留在身上，所以这里无条件钉一次。
	t.InactiveAccent = t.Accent
	if font := cmp.Or(o.Font, SansFont()); font != "" {
		t.Font = font
	}
	if o.FontSize > 0 {
		t.FontSize = o.FontSize
	} else if want := baseline().FontSize; t.FontSize != want {
		// 留 0 按文档就是「跟随系统」，所以要把上一轮写进去的绝对 DIP 退回带文字
		// 缩放的系统字号。浮点数没有可认的签名，这里只能无条件按基线写：绕过
		// Options 自己 SetTheme 调字号的宿主会被这一行盖掉。
		t.FontSize = want
	}
	if radius := cmp.Or(o.Radius, Metrics().Radius); radius > 0 {
		t.Radius = radius
	}
	// 这一档两个方向都得写数，理由同字号与强调色：起点可能是上一轮交出去的细滑块那一版。
	if o.ThinScrollbars {
		t.ScrollbarWidth = thinThumb
		t.ScrollbarStyle.ThumbWidth = thinThumb
		t.ScrollbarStyle.TrackWidth = thinTrack
		t.ScrollbarStyle.Radius = thinRadius
		t.ScrollbarStyle.Thumb = t.Scrollbar
		t.ScrollbarStyle.Hover = ScrollGrab.Mix(t.Scrollbar, t.Text, t.Dark)
		t.ScrollbarStyle.Active = ScrollActive.Mix(t.Scrollbar, t.Text, t.Dark)
	} else if isThinScrollbar(base) {
		// 几何那三个数可认，所以只在认出自己写下的那一组时才退回：宿主若在这条链之外
		// 调过滚动条，那组数不是我们的签名，不该被抹平。滚动条的宽与样式不随桌面偏好变
		// （偏好只动 Scrollbar 颜色），所以基线里这一对就是原生的默认。
		ref := baseline()
		t.ScrollbarWidth = ref.ScrollbarWidth
		t.ScrollbarStyle = ref.ScrollbarStyle
	}
	// 密度只在被启用时改写 Spacing，且从绝对参考重算（不读回 t.Spacing），
	// 所以宿主重复 Apply 也不会累加。字号保持系统值，仅作为缩放因子参与。
	if d := Metrics().Density; d != DensityDefault {
		base := cmp.Or(Metrics().SpacingBase, float32(4))
		ts := float32(1)
		if tb := Metrics().TextBase; tb > 0 && t.FontSize > 0 {
			ts = t.FontSize / tb
		}
		t.Spacing = base * ts * d.Factor()
	}
	return &t
}

// Apply 就地把 For 的结果装到 Context 上。装同一份主题是空操作，
// 所以视图根与重画那一块里重复调用它都不会额外分配主题、也不会重设根样式。
func Apply(o Options) {
	c := ui.Current()
	want := For(o)
	if got := ui.Untrack(c.Theme); got != nil && *got == *want {
		return
	}
	c.SetTheme(want)
}

// Base 返回一套干净的基色主题，供无 Context 的场景（测试、离屏绘制）取用；
// 以 MyGo 原生的明暗主题为本，只把失焦那一支按 For 的口径钉成当前强调色（基色
// 主题给明暗两套都写了 #71717a 那支灰，直接交回去会让“没挑色也没挑族”的那一面又褪成灰）。
func Base(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	t.InactiveAccent = t.Accent
	return t
}

// WithAccent 返回副本，避免一个窗口的强调色污染另一个窗口。
// 强调色被设为不透明；AccentText 取黑白中对比更高的一边，保证亮强调色上的
// 文字仍然可读（线性化 sRGB，WCAG 4.5）。
//
// AccentHover 与 AccentPressed 朝标签的对立面推：白字底下压暗、深字底下抬亮。
// 不这么定方向会伤对比——旧写法按主题明暗定向（浅色一律压暗、深色一律抬亮），
// 于是浅色主题里配上琥珀、青这类亮强调色时，标签本该是深字，一悬停底色更暗，
// 那点对比当场被吃掉。两档都在 Oklab 里走，深浅两端才是同样的重。
func WithAccent(base *ui.Theme, accent s.Color) *ui.Theme {
	if base == nil {
		panic("theme.WithAccent: base must not be nil")
	}
	if accent.A == 0 {
		// 与系统「没有强调色」等价：交回副本，什么都不改。
		t := *base
		return &t
	}
	t := *base
	accent.A = 255
	t.Accent = accent
	// 失焦那一支跟着换：留着基色主题的 #71717a，窗口一失焦就把刚挑的主色洗成灰（口径见 For）。
	t.InactiveAccent = accent
	t.AccentText = contrastFg(accent)
	// 标签是白字就往墨推、是深字就往纸推：总朝标签的对立面走，对比只涨不跌。
	edge := white
	if relativeLuminance(t.AccentText) > .5 {
		edge = black
	}
	t.AccentHover = AccentEdge.Mix(accent, edge, t.Dark)
	t.AccentPressed = AccentPressStep.Mix(accent, edge, t.Dark)
	if t.Dark {
		t.Selection = accent.Alpha(.24)
		t.Focus = accent.Alpha(.8)
	} else {
		t.Selection = accent.Alpha(.22)
		t.Focus = accent.Alpha(.55)
	}
	if base.Focus.A == 255 {
		// 用户要高对比焦点环：换强调色不能把它变回半透明。
		t.Focus.A = 255
	}
	return &t
}

// Space 返回按主题间距单位缩放后的间距（units 为倍数）。密度用
// ui.Theme.Spacing 调，原生控件与本库一起跟随。
//
// 数在装配那一轮取一次，不必包进 style.Dynamic：ui.Untrack 明说不订阅，而换主题
// 时 shell.Frame 会把子树重来一轮，这一轮读到的就是新主题。前提是那扇 Frame 的
// Theme 函数能被重新问到，见 Use 的说明。
func Space(units float32) float32 {
	c := ui.Current()
	if t := ui.Untrack(c.Theme); t != nil {
		return t.Space(units)
	}
	return units * 4
}

// RadiusKind 是常用圆角档位，避免各组件各写像素。
type RadiusKind uint8

const (
	RadiusXs RadiusKind = iota
	RadiusSm
	RadiusMd
	RadiusLg
	RadiusXl
	RadiusFull
)

// Radius 返回某档圆角的像素值：以主题（或设计语言）的基准为中心，
// 相邻档位差 2/4 DIP。基准变大时小圆角不会跟着变大，
// 因此密集面板仍然保持紧凑。
func Radius(kind RadiusKind) float32 {
	c := ui.Current()
	r := Metrics().Radius
	if r <= 0 {
		if t := ui.Untrack(c.Theme); t != nil && t.Radius > 0 {
			r = t.Radius
		} else {
			r = 6
		}
	}
	switch kind {
	case RadiusXs:
		return max(0, r-4)
	case RadiusSm:
		return max(0, r-2)
	case RadiusMd:
		return r
	case RadiusLg:
		return r + 4
	case RadiusXl:
		return r + 8
	default:
		return hugeRadius
	}
}

// FontSize 按 em 倍数返回字号（配合 ui.Element.FontSize），随主题字号缩放。
func FontSize(rem float32) float32 {
	c := ui.Current()
	if t := ui.Untrack(c.Theme); t != nil {
		return t.Rem(rem)
	}
	return rem * 14
}

// seriesPalette 是图表/色板用的分类色：一组明暗下都可分辨的色相，索引循环取用。
// 这是刻意固定的类别调色板（非主题派生），与 d3 category 同理。
var seriesPalette = []s.Color{
	s.RGB(59, 130, 246), // 蓝
	s.RGB(239, 68, 68),  // 红
	s.RGB(34, 197, 94),  // 绿
	s.RGB(245, 158, 11), // 琥珀
	s.RGB(139, 92, 246), // 紫
	s.RGB(20, 184, 166), // 青
	s.RGB(236, 72, 153), // 粉
	s.RGB(132, 204, 22), // 黄绿
	s.RGB(249, 115, 22), // 橙
	s.RGB(99, 102, 241), // 靛
}

// SeriesColor 按索引返回分类色，供多序列图表与图例共用同一映射。
func SeriesColor(index int) s.Color {
	n := len(seriesPalette)
	index %= n
	if index < 0 {
		index += n
	}
	return seriesPalette[index]
}

// contrastFg 在线性 sRGB 对比度下选黑或白中对比更高的那一边，保证文字在给定
// 底色上可读（WCAG 4.5）。两条曲线的交点在亮度 .179 附近，拿中灰值当细分不是
// 等价写法：#1677ff 那类强调色正落在两者之间，选错了就下到 4.1。
func contrastFg(bg s.Color) s.Color {
	lum := relativeLuminance(bg)
	if (lum+.05)/.05 >= 1.05/(lum+.05) {
		return black
	}
	return white
}

// relativeLuminance 使用线性化 sRGB，避免凭 RGB 均值误判饱和色亮度。
func relativeLuminance(c s.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= .04045 {
			return value / 12.92
		}
		return math.Pow((value+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}
