package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// 驻波把盘上同一测量沿传输线展开：反射与入射相干，相长处电压高、相消处低。
// 波峰波谷相距半波长，与盘缘刻度一致；线沿直径布置，负载在短路端，
// 半波长在对端，高度表该处电压。匹配线为平坦包络，即处处同压。

// waveSamples 为沿线采样点数；取奇使中点落在正中，足够密以画出四五个波峰的形态。
const waveSamples = 121

// crest 为线上一点包络：at 为图表单位位置（负载 -1 至半波长 +1），
// tall 为离轴高度，占半径比例，经 disk 变为 DIP。
type crest struct {
	at   float32
	tall float32
}

// StandingWaveAt 给定负载反射系数 g，距负载 wavelengths 处电压驻波幅度。
// 入射归一为 1；匹配处处为 1，全反射节点为零。相位随距离倍频，故半波长即全周期。
func StandingWaveAt(g Gamma, wavelengths float64) float64 {
	m := math.Min(g.Magnitude(), 1)
	// 圆心读数恒为零；相位定为 0 而非未定义，因结果与之无关。
	phase := g.Angle() - 4*math.Pi*wavelengths
	return math.Sqrt(1 + m*m + 2*m*math.Cos(phase))
}

// waveTall 为相对该线最大驻波之比，波腹为 1、波节最小，对应驻波表读数（上下颠倒）。
func waveTall(g Gamma, wavelengths float64) float64 {
	m := math.Min(g.Magnitude(), 1)
	return StandingWaveAt(g, wavelengths) / (1 + m)
}

// waveCrests 沿直径采样包络，波腹高达 reach 倍半径。在图表平面计算，
// 旋转盘则线随直径，小盘与大盘同形；由采样绘制，使曲线、填充与刻度一致。
func waveCrests(g Gamma, reach float32) []crest {
	out := make([]crest, waveSamples)
	for i := range out {
		f := float64(i) / (waveSamples - 1)
		out[i] = crest{
			at:   float32(-1 + 2*f),
			tall: float32(waveTall(g, f*0.5)) * reach,
		}
	}
	return out
}

// wave 取绘制驻波所用的 Gamma：优先指针/键盘读数，否则盘上首个测量点。
// 皆无则无法沿线作答，画空带无意义。
func (ch *chart) wave() (Gamma, bool) {
	if v := ch.view; v.Shown {
		return v.gamma, true
	}
	for _, pt := range ch.props.Points {
		if g := FromZ(pt.Z); g.Inside() {
			return g, true
		}
	}
	return Gamma{}, false
}

// paintWave 沿直径绘包络：淡带表幅度、实线表峰、波节波腹加刻度；全部裁在盘内。
func (ch *chart) paintWave(p *ui.Painter, pal Palette, d disk) {
	g, ok := ch.wave()
	if !ok || d.R <= 0 {
		return
	}
	crests := waveCrests(g, pal.WaveReach)
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.ClipPath(face, func() {
		// 先画最宽光晕，使峰脊像实体而非贴在网格上的线。
		p.FillPath(waveRibbon(d, crests, 1.6), pal.Wave.Alpha(0.12))
		ribbon := waveRibbon(d, crests, 1)
		p.FillPath(ribbon, pal.Wave.Alpha(0.3))
		p.StrokePath(ribbon.Join(ui.RoundJoin), max(pal.RingWidth, 0.5), pal.Wave)
		paintWaveNodes(p, pal, d, g, crests)
	})
}

// waveRibbon 为包络与其镜像之间的闭合带，外扩系数 k；填充与描边共用一路径以免错位。
func waveRibbon(d disk, crests []crest, k float32) *ui.Path {
	path := &ui.Path{}
	for i, c := range crests {
		x, y := d.at(Gamma{Re: float64(c.at), Im: float64(c.tall) * float64(k)})
		if i == 0 {
			path.MoveTo(x, y)
			continue
		}
		path.LineTo(x, y)
	}
	for i := len(crests) - 1; i >= 0; i-- {
		c := crests[i]
		x, y := d.at(Gamma{Re: float64(c.at), Im: -float64(c.tall) * float64(k)})
		path.LineTo(x, y)
	}
	return path.Close()
}

// paintWaveNodes 在波节与波腹画刻度，对应线长测量两点；匹配线无起伏故不画刻度。
func paintWaveNodes(p *ui.Painter, pal Palette, d disk, g Gamma, crests []crest) {
	if g.Magnitude() <= 0 {
		return
	}
	tick := float64(max(pal.Dot, 2)) / float64(d.R)
	for i := 1; i < len(crests)-1; i++ {
		prev, at, next := crests[i-1].tall, crests[i].tall, crests[i+1].tall
		falls, stands := at < prev && at < next, at > prev && at > next
		if !falls && !stands {
			continue
		}
		// 波腹刻度画在包络外，波节横跨轴线，与印刷史密斯图习惯一致。
		lo, hi := float64(at), float64(at)+tick
		if falls {
			lo, hi = -tick, tick
		}
		x0, y0 := d.at(Gamma{Re: float64(crests[i].at), Im: lo})
		x1, y1 := d.at(Gamma{Re: float64(crests[i].at), Im: hi})
		p.Line(x0, y0, x1, y1, max(pal.RingWidth, 0.5), pal.Wave)
	}
}
