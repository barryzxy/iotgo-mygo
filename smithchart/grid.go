package smithchart

import (
	"math"
	"sort"
)

// Circle 是网格中的一整条圆环，位于图表自身平面上：圆心及半径以圆盘半径为单位，
// 坐标轴向右、向上；视图再将其翻转到窗口的 y 方向。
type Circle struct {
	CX, CY, R float64
}

// Arc 是圆盘上圆的一段：所属圆及其两端所在角度，以圆心为原点、
// 自右侧起逆时针的弧度。
type Arc struct {
	CX, CY, R float64
	From, To  float64
}

// At 返回圆环上该角度处的点。
func (c Circle) At(angle float64) Gamma {
	return Gamma{
		Re: c.CX + c.R*math.Cos(angle),
		Im: c.CY + c.R*math.Sin(angle),
	}
}

// Sweep 从第一端到第二端沿较短路径扫过的弧度。
// 电抗弧始终是所在圆上的较短一段，因其圆心不在圆盘内；
// 若走长弧会画出图外那段弧，被动器件在那里本无测量意义。
func (a Arc) Sweep() float64 {
	d := a.To - a.From
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d <= -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// At 返回弧上从首端（0）到末端（1）之间该分数处的点。
func (a Arc) At(f float64) Gamma {
	return Circle{CX: a.CX, CY: a.CY, R: a.R}.At(a.From + a.Sweep()*f)
}

// ResistanceRing 是阻抗实部为 r 的点构成的圆：圆心 (r/(1+r), 0)，
// 从圆盘右缘开路点向内延伸至 r 所标位置。
// 零电阻为圆盘本身边缘，负值或无穷则不是圆，由第二个返回值说明。
func ResistanceRing(r float64) (Circle, bool) {
	if !(r >= 0) || math.IsInf(r, 1) {
		return Circle{}, false
	}
	return Circle{CX: r / (1 + r), R: 1 / (1 + r)}, true
}

// ReactanceRing 是阻抗虚部为 x 的点构成的弧：圆心 (1, 1/x)、半径 1/|x| 的圆上
// 圆盘保留的那段。它们均过右缘开路点，故开路处不标电抗；
// 虚部为零则是实轴而非弧。
func ReactanceRing(x float64) (Arc, bool) {
	if x == 0 || math.IsNaN(x) || math.IsInf(x, 0) {
		return Arc{}, false
	}
	cy := 1 / x
	// 圆再次与圆盘边缘相交处，即弧的远端。
	end := Gamma{Re: (x*x - 1) / (x*x + 1), Im: 2 * x / (x*x + 1)}
	return Arc{
		CX:   1,
		CY:   cy,
		R:    math.Abs(cy),
		From: math.Atan2(-cy, 0),
		To:   math.Atan2(end.Im-cy, end.Re-1),
	}, true
}

// QCircle 是品质因数为 q 的点构成的弧——按随附电阻量的电抗 |X|/R 定义。
// 在图表平面上解出后，它们落在轴上或下、偏离匹配中心的圆上，
// 范围恰经过短路与开路，即该电抗量化为零或无穷之处。
// 返回的弧为轴上半部（感性）；同品质的电容为其镜像。
// 品质为零则是轴本身，过大则图中亦无对应弧。
func QCircle(q float64) (Arc, bool) {
	if !(q > 0) || math.IsInf(q, 1) {
		return Arc{}, false
	}
	cy := -1 / q
	// 两端均在实轴上、分别位于圆盘两缘，故其间弧取较短路径经顶部。
	return Arc{
		CX:   0,
		CY:   cy,
		R:    math.Hypot(1, cy),
		From: math.Atan2(-cy, -1),
		To:   math.Atan2(-cy, 1),
	}, true
}

// QLabel 是品质弧标数位置：弧顶与虚轴交处，
// 同族其它弧在此处最不易彼此靠近。
func QLabel(q float64) Gamma {
	if !(q > 0) || math.IsInf(q, 1) {
		return Gamma{}
	}
	cy := -1 / q
	return Gamma{Im: cy + math.Hypot(1, cy)}
}

// DefaultQ 是未指定品质时图表绘制的默认集合：与印刷版图 Q 刻度一致，
// 从略呈感性到几乎全是电抗。
func DefaultQ() []float64 { return []float64{0.5, 1, 2, 3, 5, 10} }

// VSWRCircle 是相对匹配中心反射幅度为给定驻波比 v 的圆环：|Γ| = (v − 1)/(v + 1)。
// 比值为 1 即中心自身、无需圆环；小于 1 则无可绘圆环。
func VSWRCircle(v float64) (Circle, bool) {
	if !(v > 1) || math.IsInf(v, 1) {
		return Circle{}, false
	}
	return Circle{R: (v - 1) / (v + 1)}, true
}

// ResistanceLabel 是电阻环标数位置：朝向短路方向与实轴的交点。
// 右缘处各环均过、不作读数。
func ResistanceLabel(r float64) Gamma {
	return Gamma{Re: (r - 1) / (r + 1)}
}

// ReactanceLabel 是电抗弧标数位置：远离开路的一端、落在弧上而非图外，
// 因每条弧须在曲线尽头标数。
func ReactanceLabel(x float64) Gamma {
	a, ok := ReactanceRing(x)
	if !ok {
		return Gamma{}
	}
	g := a.At(1)
	m := g.Magnitude()
	if m == 0 {
		return g
	}
	return Gamma{Re: g.Re / m * arcLabel, Im: g.Im / m * arcLabel}
}

// RimMark 是图缘刻度上的一处标记：Angle 所读角度、自右缘逆时针；
// Label 为需标数时的文字。
type RimMark struct {
	Angle float64
	Label string
}

// 图缘自有刻度，与印刷版图一致：每 0.002 波长一刻度、每 0.01 标数；
// 反射系数角度每 2° 一刻度、每 10° 标数。
const (
	rimStep         = 0.002
	rimLabel        = 0.01
	rimDegreesStep  = 2
	rimDegreesLabel = 10
)

// RimTicks 是朝向发生器的波长刻度：半波长绕圆盘一圈，
// 每 step 一刻度、每 label 一数。刻度自左侧短路起顺时针递增，
// 故角度为 π 减去四倍距离对应的弧度。
func RimTicks(step, label float64) []RimMark {
	return rimMarks(step, label, false)
}

// RimTicksLoad 是同一刻度朝向负载的读法：位置相同、数值相差半波长。
// 印刷版图与 vue-smith-chart 在每一处内外两列并读，
// 因同一位置两种说法——朝向发生器 0.00 即朝向负载 0.50，短路两侧等价。
func RimTicksLoad(step, label float64) []RimMark {
	return rimMarks(step, label, true)
}

// rimMarks 构建波长刻度，由 toLoad 决定写哪一种读数。
// step 无有效间隔，或标数密于刻度，则返回 nil。
func rimMarks(step, label float64, toLoad bool) []RimMark {
	if !(step > 0) || label < step {
		return nil
	}
	var out []RimMark
	for i := 0; ; i++ {
		w := float64(i) * step
		if w >= 0.5 {
			break
		}
		m := RimMark{Angle: math.Pi - 4*math.Pi*w}
		if k := w / label; math.Abs(k-math.Round(k)) < 1e-9 {
			v := math.Round(k) * label
			if toLoad {
				v = 0.5 - v
			}
			m.Label = figure(v, 2)
		}
		out = append(out, m)
	}
	return out
}

// RimDegrees 是反射系数角度沿图缘的刻度：每 step 度一刻度、每 label 度一数，
// 自短路处 180° 经顶部 90° 至开路 0°。与波长刻度同向，
// 以印刷版图打印的度数表示；角度含义同 RimMark，自右缘逆时针。
func RimDegrees(step, label float64) []RimMark {
	if !(step > 0) || label < step {
		return nil
	}
	var out []RimMark
	for a := 180.0; a > -180.0; a -= step {
		m := RimMark{Angle: a * math.Pi / 180}
		if k := a / label; math.Abs(k-math.Round(k)) < 1e-9 {
			m.Label = figure(math.Round(k)*label, 0)
		}
		out = append(out, m)
	}
	return out
}

// Density 表示一族圆环的疏密，供调用方取图表绘制用的阶梯而非自列数值。
// 零值为历来默认；未赋值的 Density 不附带环列含义。
type Density int

const (
	// DensityStandard 与印刷版图同名：读数所依的主环，且可标数。
	DensityStandard Density = iota
	// DensityCoarse 仅保留手容易指的环——匹配负载及近旁两三档——
	// 用于小图或需在其上叠曲线、以免网格过密。
	DensityCoarse
	// DensityFine 是测量读数用的密阶梯，可标可画：
	// 与网格下密网相同数值，图表可要求写出而非仅作细线。
	DensityFine
	// DensityOff 完全不绘该族。作为阶梯选项而非空切片，
	// 关闭网格只需一种选择，调用方不必区分 nil 与空列。
	DensityOff
)

// Resistance 返回该 Density 对应的电阻阶梯：标准环、粗图三档、
// 完整印刷阶梯，或无。
func (d Density) Resistance() []float64 {
	switch d {
	case DensityCoarse:
		return []float64{0.5, 1, 2}
	case DensityFine:
		return FineResistance()
	case DensityOff:
		return []float64{}
	}
	return DefaultResistance()
}

// Reactance 返回该 Density 对应的电抗阶梯。粗图保留匹配负载两侧的弧；
// 密阶梯在弧易与圆盘边缘混淆处截止。
func (d Density) Reactance() []float64 {
	switch d {
	case DensityCoarse:
		return []float64{-2, -1, 1, 2}
	case DensityFine:
		return FineReactance()
	case DensityOff:
		return []float64{}
	}
	return DefaultReactance()
}

// DefaultResistance 与 DefaultReactance 是调用方未指定时图表绘制的默认环列，
// 与印刷版图一致。每次返回新切片以免被改写。
func DefaultResistance() []float64 { return []float64{0.2, 0.5, 1, 2, 5} }

func DefaultReactance() []float64 {
	return []float64{-5, -2, -1, -0.5, -0.2, 0.2, 0.5, 1, 2, 5}
}

// thinEnds 是各半轴自匹配中心向外、完整保留阶梯的比例。
// 该范围内印刷版图环间距最大、适于目测读数；
// 切换疏密主要针对尾部，各族曲线向两端收敛之处。
const thinEnds = 0.7

// thinLevels 将尾部划分为几带，从而决定自图中部至边缘
// 相邻梯级间距须放大多少倍才被保留。若每级只留一格间距即一道裁剪，
// 印刷 mesh 并非一道而止：分阶段变疏，格宽逐级翻倍直至与数字同宽。
// 带数按 thinEnds 所留区间计，尾部逐步放弃而非一次裁尽。
const thinLevels = 3

// thinLevel 是梯级距中心 DIP 所在尾部阶段：中部完整区内为 0，
// 越界后每多一带加 1。贴在边缘的梯级属最后一带而非越界。
func thinLevel(a, reach float64) int {
	zone := reach * thinEnds
	band := reach - zone
	if reach <= 0 || band <= 0 || a < zone {
		return 0
	}
	level := int((a - zone) / band * thinLevels)
	if level > thinLevels-1 {
		return thinLevels - 1
	}
	return level
}

// thinRoom 是距中心 DIP 的梯级须比前一档多留的间距：
// 图表基准间距，按所在尾部阶段每阶段翻倍。
func thinRoom(a, reach float64, gap float32) float64 {
	return float64(gap) * float64(int(1)<<thinLevel(a, reach))
}

// thinLadder 从阶梯中裁掉两端过密部分。各族圆环均过开路，
// 匹配点之外又向短路收拢，故密于印刷版图名示的少数环时
// 轴两端会叠成墨墙：宽距小于该阶段要求间距的梯级既难指也难读。
// cross 给出梯级与实轴交点，为圆盘半径的有符号比例——与同邻环最大横向距、
// 亦是标数处；group 为其所属 crowd（收敛向哪一端，
// 对弧还含绘于轴哪一侧）：曲线与其镜像同交实轴却互不重合。
// 自匹配中心向外走，过密一对中舍弃较远者，间距要求以该档自身为准。
//
// 尾部各阶段在过密延伸到处重新起算，同印刷 mesh：
// 进入新阶段的首档画在该阶段边界，仅需全局线距而非本阶段加倍间距。
// 若要求其本阶段加倍间距，阶段开口会宽于格宽，疏化像两段未衔接的网。
// 阶段内仍为贪心：首档之后每档须满足本阶段间距，疏化才分阶段而非单界即止。
// 保留顺序与原列表相同，即绘制与标数顺序。
func thinLadder(vals []float64, reach, gap float32, cross func(float64) float64, group func(float64) int) []float64 {
	at := make([]float64, len(vals))
	order := make([]int, len(vals))
	for i, v := range vals {
		at[i] = cross(v) * float64(reach)
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return math.Abs(at[order[i]]) < math.Abs(at[order[j]])
	})
	zone := float64(reach) * thinEnds
	span := float64(reach)
	keep := make([]bool, len(vals))
	last := map[int]float64{}
	stage := map[int]int{}
	for _, i := range order {
		g := group(vals[i])
		a := math.Abs(at[i])
		level := thinLevel(a, span)
		prev, seen := last[g]
		room := thinRoom(a, span, gap)
		switch {
		case !seen, a < zone:
			room = 0
		case level > stage[g]:
			room = float64(gap)
		}
		if seen && math.Abs(at[i]-prev) < room {
			continue
		}
		keep[i], last[g], stage[g] = true, at[i], level
	}
	out := make([]float64, 0, len(vals))
	for i, v := range vals {
		if keep[i] {
			out = append(out, v)
		}
	}
	return out
}

// thinResistance 在两端裁剪电阻阶梯，以 r 的环与实轴交点 (r−1)/(r+1) 度量。
func thinResistance(vals []float64, reach, gap float32) []float64 {
	return thinLadder(vals, reach, gap, func(r float64) float64 {
		return (r - 1) / (r + 1)
	}, func(r float64) int {
		if r < 1 {
			return -1
		}
		return 1
	})
}

// thinReactance 对电抗弧同样处理：圆在远离开路处与实轴交于 (x²−1)/(x²+1)，
// 亦是弧终点与标数处。感性与同量电容分侧绘制，各自疏化。
func thinReactance(vals []float64, reach, gap float32) []float64 {
	return thinLadder(vals, reach, gap, func(x float64) float64 {
		return (x*x - 1) / (x*x + 1)
	}, func(x float64) int {
		g := 0
		if x < 0 {
			g++
		}
		if math.Abs(x) > 1 {
			g += 2
		}
		return g
	})
}
