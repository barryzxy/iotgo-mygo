package smithchart

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Scheme 是图表可套用的整套印刷外观：为纸张、幻灯片或黑白复印而非当前窗口所绘时使用的四套配色。
// 每套说明相同五类——阻抗线、作为另一读数的 admittance 网、驻波环、等 Q 弧及其间标记——
// 并用颜色与线型双重区分，以便单色印刷、色觉障碍或缩进图注时仍是同一图表。
//
// Scheme 不限定更多。盘面、轮圈、数字与刻度仍来自 theme，因印刷图网格是浅灰，
// 深底上的浅灰会消失；各曲线强度由图表规则统一，四套仅是色相而非四套层级。
type Scheme uint8

const (
	// SchemeInstrument 为仪器屏：深蓝测量、砖红 admittance、金色标记便于辨认。
	SchemeInstrument Scheme = iota + 1
	// SchemeBalanced 适合幻灯：色相分得开、远距离可辨、不过分抢眼。
	SchemeBalanced
	// SchemeAcademic 为期刊插图：近黑墨强调论文主线，其余退后。
	SchemeAcademic
	// SchemeMono 经复印仍可读：四档灰度，层级全靠线型——实线、长虚线、虚线、点线。
	SchemeMono
)

// Schemes 返回图表提供的全部 Scheme，顺序为供调用方展示用：从最艳到无色。
func Schemes() []Scheme {
	return []Scheme{SchemeInstrument, SchemeBalanced, SchemeAcademic, SchemeMono}
}

// schemeLook 是一套 Scheme 五色墨全强度及两种仅靠颜色说不清的线型：
// 第二层网如何退后、等 Q 弧如何断续。
type schemeLook struct {
	z, y, vswr, quality, mark s.Color
	admit, qualityStyle       Style
}

// schemes 为四套查表，顺序同 Schemes。未收录的 Scheme 退回 theme 外观而非 panic：
// 窗口保存的下标可跨版本，昨日配色无需解释。
var schemes = map[Scheme]schemeLook{
	SchemeInstrument: {
		z: s.Hex("#204099"), y: s.Hex("#C42828"), vswr: s.Hex("#707070"),
		quality: s.Hex("#559955"), mark: s.Hex("#F5B800"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeBalanced: {
		z: s.Hex("#1F78B4"), y: s.Hex("#E67E22"), vswr: s.Hex("#888888"),
		quality: s.Hex("#884499"), mark: s.Hex("#F5B800"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeAcademic: {
		z: s.Hex("#222222"), y: s.Hex("#3366AA"), vswr: s.Hex("#999999"),
		quality: s.Hex("#774488"), mark: s.Hex("#CC7722"),
		admit: StyleSolid, qualityStyle: StyleDashDot,
	},
	SchemeMono: {
		// 四档灰度无色相可依赖，故全靠线型：admittance 网最细且最断续，表示最后读。
		z: s.Hex("#222222"), y: s.Hex("#444444"), vswr: s.Hex("#777777"),
		quality: s.Hex("#999999"), mark: s.Hex("#111111"),
		admit: StyleLongDash, qualityStyle: StyleDotted,
	},
}

// schemeGrid 是 Scheme 墨色绘成网格时稀释比例：色相供眼跟随，强度允许多条曲线而不成灰块。
// 数据线不用这些比例——Scheme 要点是盘上扬扫线为盘上最强线。
const (
	schemeRing    = .60
	schemeAxis    = .45
	schemeFine    = .78
	schemeAdmit   = .55
	schemeVSWR    = .45
	schemeQuality = .50
	// schemeWeight 是第二层网线宽相对阻抗网：细四分之一，同印刷图两网比例，
	// 也是该色可较浓的原因。
	schemeWeight = float32(0.8)
	// schemeTrace 为扫描线线宽，主线且比所对照网格更粗，与 Scheme 无关。
	schemeTrace = float32(1.6)
)

// Palette 将 Scheme 化为图表在 theme 盘面上的外观。
//
// 两条规则由图表承担，而非事后在页面上修补：
//
//   - 强度来自层级。Scheme 墨色对读者关注处（扫描、标记、读数数字）全浓度，
//     对照处（阻抗网格、其下细网、参考环）混回盘面，使网格落在印刷图区间、不与叠线争抢。
//   - 明暗来自 theme。深墨适合纸面；原样铺深底会与底同色，故深 theme 先将各色推向 theme 文字色。
//     色相与四套 Scheme 差异保留，仅改变所读强度。
//
// Scheme 未说明的——盘面、边、轮圈刻度与数字、驻波——由 theme 补全，同任意局部 Palette。
// 本包未收录的 Scheme 等价于未要求 Scheme 时的 DefaultPalette 外观。
// 接收者不叫 s：本文件用 s 作为 style 包的别名（全仓惯例），一个叫 s 的接收者会在
// 方法体里把样式包遮掉，于是 ink 闭包的 s.Color 指的是 Scheme 的字段而不是颜色类型。
func (sch Scheme) Palette(t *ui.Theme) Palette {
	d := DefaultPalette(t)
	look, ok := schemes[sch]
	if !ok {
		return d
	}
	ink := func(c s.Color) s.Color { return liftedOnDark(c, t) }
	z, face := ink(look.z), d.Disk
	return Palette{
		Ring:       z.Mix(face, schemeRing),
		Axis:       z.Mix(face, schemeAxis),
		Fine:       z.Mix(face, schemeFine),
		Admittance: ink(look.y).Mix(face, schemeAdmit),
		VSWR:       ink(look.vswr).Mix(face, schemeVSWR),
		Quality:    ink(look.quality).Mix(face, schemeQuality),
		Trace:      z,
		Mark:       ink(look.mark),
		Readout:    z,

		AdmittanceWidth: d.RingWidth * schemeWeight,
		TraceWidth:      schemeTrace,
		AdmittanceStyle: look.admit,
		VSWRStyle:       StyleDashed,
		QualityStyle:    look.qualityStyle,
	}
}

// liftedOnDark 将 Scheme 墨色按本 theme 盘面可读化：面足够深时向文字色靠拢，否则保持 Scheme 所名颜色。
// 阈值与设计系统 theme 的深浅判定一致，使图表与窗口对「深底」意见相同。
func liftedOnDark(c s.Color, t *ui.Theme) s.Color {
	if t == nil || relativeLuminance(t.Surface) >= .35 {
		return c
	}
	return c.Mix(t.Text, .45)
}

// relativeLuminance 为颜色的线性化 sRGB 相对亮度，用于判断盘面深浅：
// 三通道均值会把饱和蓝读亮、淡黄读暗，二者都会损害图表可读性。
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
