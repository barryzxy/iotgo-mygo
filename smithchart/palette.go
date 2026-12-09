package smithchart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette 是图表的语义颜色与度量集合。默认随窗口 theme，
// 因此在任一外观下图表都易读；需要印刷图或仪器屏外观时由调用方传入自定义值。
//
// Palette 可只指定一项。未设颜色（ui.Color 零值即 alpha 为 0）视为沿用 theme，
// 故传入 {Ring: red} 会着色网格，而不会把绘制面清空。
type Palette struct {
	// Disk 是图盘面，Edge 是盘面止于的轮圈。
	Disk s.Color
	Edge s.Color
	// Ring 是网格线，Axis 是叠在其上的实轴（各电阻圆相交、电抗为零处）。
	Ring s.Color
	Axis s.Color
	// Fine 是命名网格下方的细密网，比网格更淡，
	// 以便叠在其上的测量线仍更醒目。
	Fine s.Color
	// Tick 是轮圈刻度，Text 是标出各圆环的数值；Small 用于更密的轮圈刻度。
	Tick  s.Color
	Text  s.Color
	Small s.Color
	// Trace 是测量线，Mark 是其上的点。Readout 是指针所求读数，
	// VSWR 是穿过该点的圆环。
	Trace   s.Color
	Mark    s.Color
	Readout s.Color
	VSWR    s.Color
	// Match 是从钉住的负载沿匹配网络到圆心的路径，
	// 叠在网格上以便沿等 r、等 g 段跟随。
	Match s.Color
	// Admittance 是第二层网络的线：导纳与电纳圆叠在阻抗圆上；
	// 印刷图常用独立颜色以便交叉处区分。另有独立线宽与 Style，
	// 因为双网同盘需表明读数取自哪一层；印刷图让另一层退后（更细、虚线或二者）。
	// 也可更粗，那是调用方画第二张图而非同一图翻转。
	Admittance s.Color
	// Quality 是等 Q 弧，Wave 是沿轴绘制的驻波。二者供对照网格而非衬托网格，
	// 故均弱于测量线。
	Quality s.Color
	Wave    s.Color
	// 三种 Style 在调用方需用线型而非墨色区分参考曲线时区分驻波环、等 Q 弧与第二层网：
	// 驻波环虚线、等 Q 弧点划线、第二层网细虚线。见 Style。
	AdmittanceStyle Style
	VSWRStyle       Style
	QualityStyle    Style
	MatchStyle      Style

	// 度量单位为 DIP。
	RingWidth  float32
	EdgeWidth  float32
	TraceWidth float32
	MarkWidth  float32
	TickWidth  float32
	FineWidth  float32
	// AdmittanceWidth 是第二层网的线宽。未指定时与阻抗网相同；
	// 仅指定颜色时仍是双网同线宽、靠墨色区分。
	AdmittanceWidth float32
	// TextSize 标圆环数字，SmallSize 标轮圈刻度（更密）。
	TextSize  float32
	SmallSize float32
	// Dot 是点标记的横向尺寸。
	Dot float32
	// RimTick、RimTickMajor 是轮圈刻度超出盘边的长度，带数字者更长。
	RimTick      float32
	RimTickMajor float32
	// RimReach 是轮圈数字第一列写出盘边的距离（以该字号计），
	// RimGap 是相邻列最小间距。三列为朝向发生器波长、朝向负载波长、
	// 反射系数角，顺序同印刷图；列宽超过 RimGap 时由本列数字把下一列外推，
	// 因数字直立书写且沿短路边共线。
	RimReach float32
	RimGap   float32
	// WaveReach 是驻波相对盘半径、在最高波峰处离轴的距离比例。
	// 包络是整条线波节到波腹间的电压，故是预留空间而非必须贴合的尺寸。
	WaveReach float32
}

// Style 描述图表线条如何描边：整线或自身断续。零值表示未指定而非实线，
// 以便 Palette 可只填一项；调用方未指定线型时仍用既有默认（网格实线、驻波环虚线）。
//
// 虚线样式按线宽而非 DIP 计量，缩小到窗口一角时断续仍可读；
// 固定 DIP 的图案在小盘上会变成近似实线。
type Style uint8

const (
	// StyleUnset 表示未指定线型，采用该角色的默认 Style。
	StyleUnset Style = iota
	// StyleSolid 为整线：网格及叠在其上的扫描线。
	StyleSolid
	// StyleDashed 为参考线样式，一段实线一段空白各一单位长度，
	// 即图表历来用于驻波环的断续。
	StyleDashed
	// StyleLongDash 为加长实线段的断续，印刷图用于希望后读的曲线。
	StyleLongDash
	// StyleDashDot 为点划线：实线、空白、点、空白。
	StyleDashDot
	// StyleDotted 为仅由点构成的最淡线型，约四分之一为墨、其余透出盘面。
	StyleDotted
)

// apply 将本 Style 应用到 path。实线保持调用方路径与线帽不变，
// 以免「未设样式」改动任何像素。点线类用 RoundCap，因零长度 dash 仅靠圆帽可见。
func (s Style) apply(path *ui.Path, w float32) {
	switch s {
	case StyleDashed:
		path.Cap(ui.ButtCap).Dash(0, 3*w, 3*w)
	case StyleLongDash:
		path.Cap(ui.ButtCap).Dash(0, 6*w, 3*w)
	case StyleDashDot:
		path.Cap(ui.RoundCap).Dash(0, 5*w, 2.5*w, 0, 2.5*w)
	case StyleDotted:
		path.Cap(ui.RoundCap).Dash(0, 0, 2.5*w)
	}
}

// DefaultPalette 取 theme 颜色并补上 theme 无对应项的：网格、轮圈刻度、穿过读数的圆环。
func DefaultPalette(t *ui.Theme) Palette {
	if t == nil {
		t = &ui.Theme{}
	}
	return Palette{
		Disk: t.Surface,
		Edge: t.Border,
		// 网格若与轮廓同样醒目会与测量线争抢，故圆环混入盘面色退后。
		Ring: t.Border.Mix(t.Surface, 0.45),
		Axis: t.Border.Mix(t.Text, 0.35),
		// 细密网比上层网格更退入盘面，避免百条线读成一片灰。
		Fine: t.Border.Mix(t.Surface, 0.72),
		Tick: t.TextMuted,
		Text: t.TextMuted,
		// 轮圈数字更密，让给标网格的 Text。
		Small:   t.TextMuted.Alpha(0.75),
		Trace:   t.Accent,
		Mark:    t.Accent,
		Readout: t.Text,
		VSWR:    t.Accent.Mix(t.Warning, 0.45),
		// 第二层网避开 accent，双网显示时用两色而非一色两强度区分。
		Admittance: t.Success.Mix(t.Surface, 0.35),
		Quality:    t.Warning.Mix(t.Border, 0.4),
		// 驻波来自反射而非网格，故避开 Q 弧琥珀色与扫描 accent；
		// danger 略混 accent 得印刷图电压阴影的玫瑰色，亮暗主题下仍可读。
		Wave:  t.Danger.Mix(t.Accent, 0.22),
		Match: t.Accent.Mix(t.Danger, 0.35),

		RingWidth:  1,
		EdgeWidth:  1.5,
		TraceWidth: 2,
		MarkWidth:  1.5,
		TickWidth:  1,
		FineWidth:  0.75,
		// 第二层网保持阻抗网线宽直至调用方要求更细；驻波环保持历来使用的虚线。
		AdmittanceStyle: StyleSolid,
		VSWRStyle:       StyleDashed,
		QualityStyle:    StyleSolid,
		MatchStyle:      StyleLongDash,
		AdmittanceWidth: 1,
		TextSize:        11,
		SmallSize:       9,
		Dot:             4,
		RimTick:         3,
		RimTickMajor:    6,
		RimReach:        1.3,
		RimGap:          0.7,
		WaveReach:       0.3,
	}
}

// filled 用 d 补全本 Palette 未指定的项：度量为零者与 alpha 为零的颜色。
// 自带外观的调用方仍期望有轮圈刻度与细密网；画在透明盘上不可读，
// 故未设度量或颜色视同默认。刻意设色的 alpha 不会为零，要淡线则保留调用方所设。
func (p Palette) filled(d Palette) Palette {
	p.RingWidth = orDefault(p.RingWidth, d.RingWidth)
	p.EdgeWidth = orDefault(p.EdgeWidth, d.EdgeWidth)
	p.TraceWidth = orDefault(p.TraceWidth, d.TraceWidth)
	p.MarkWidth = orDefault(p.MarkWidth, d.MarkWidth)
	p.TickWidth = orDefault(p.TickWidth, d.TickWidth)
	p.FineWidth = orDefault(p.FineWidth, d.FineWidth)
	p.AdmittanceWidth = orDefault(p.AdmittanceWidth, orDefault(p.RingWidth, d.AdmittanceWidth))
	p.AdmittanceStyle = orStyle(p.AdmittanceStyle, d.AdmittanceStyle)
	p.VSWRStyle = orStyle(p.VSWRStyle, d.VSWRStyle)
	p.QualityStyle = orStyle(p.QualityStyle, d.QualityStyle)
	p.MatchStyle = orStyle(p.MatchStyle, d.MatchStyle)
	p.TextSize = orDefault(p.TextSize, d.TextSize)
	p.SmallSize = orDefault(p.SmallSize, d.SmallSize)
	p.Dot = orDefault(p.Dot, d.Dot)
	p.RimTick = orDefault(p.RimTick, d.RimTick)
	p.RimTickMajor = orDefault(p.RimTickMajor, d.RimTickMajor)
	p.RimReach = orDefault(p.RimReach, d.RimReach)
	p.RimGap = orDefault(p.RimGap, d.RimGap)
	p.WaveReach = orDefault(p.WaveReach, d.WaveReach)
	p.Disk = orColor(p.Disk, d.Disk)
	p.Edge = orColor(p.Edge, d.Edge)
	p.Ring = orColor(p.Ring, d.Ring)
	p.Axis = orColor(p.Axis, d.Axis)
	p.Fine = orColor(p.Fine, d.Fine)
	p.Tick = orColor(p.Tick, d.Tick)
	p.Text = orColor(p.Text, d.Text)
	p.Small = orColor(p.Small, d.Small)
	p.Trace = orColor(p.Trace, d.Trace)
	p.Mark = orColor(p.Mark, d.Mark)
	p.Readout = orColor(p.Readout, d.Readout)
	p.VSWR = orColor(p.VSWR, d.VSWR)
	p.Admittance = orColor(p.Admittance, d.Admittance)
	p.Quality = orColor(p.Quality, d.Quality)
	p.Wave = orColor(p.Wave, d.Wave)
	p.Match = orColor(p.Match, d.Match)
	return p
}

// Drawn 返回图表实际描边所用的 Palette：未指定项取自 theme 默认外观，
// 即 Chart 画第一根线前的填充结果。
//
// 导出供在图旁展示墨色（图例或色条回传颜色）的主机使用；局部 Palette 无法知图表如何补全，
// 图例若不用盘面实际 Palette 会误导。
func (p Palette) Drawn(t *ui.Theme) Palette { return p.filled(DefaultPalette(t)) }

func orDefault(v, d float32) float32 {
	if v == 0 {
		return d
	}
	return v
}

// orStyle 在未指定线型时返回默认 Style。零值为未写入的 Style，
// 图表所画线型非零，故二者可区分。
func orStyle(v, d Style) Style {
	if v == StyleUnset {
		return d
	}
	return v
}

// orColor 在未指定颜色时返回默认色。ui.Color 零 alpha 表示未写入，
// 图表所用墨必有 alpha，故不与故意设为透明的颜色混淆。
func orColor(v, d s.Color) s.Color {
	if v.A == 0 {
		return d
	}
	return v
}

// TraceColor 返回无自有颜色的 trace 所用颜色。图表不自带系列色表；
// 第二条、第三条线可用 theme accent 混色区分。
func (p Palette) TraceColor(i int) s.Color {
	set := []s.Color{p.Trace, p.VSWR, p.Mark.Mix(p.VSWR, 0.5), p.Readout}
	return set[i%len(set)]
}
