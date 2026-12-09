package smithchart

import (
	"math"
	"sort"
	"strconv"
)

// MatchZ0 是无源匹配网络的目标归一化阻抗：图表圆心，负载等于参考阻抗。
var MatchZ0 = Z{R: 1, X: 0}

// MatchElementKind 是匹配网络中的一步：串联或并联，L 或 C。
type MatchElementKind string

const (
	MatchSeriesL MatchElementKind = "series_L"
	MatchSeriesC MatchElementKind = "series_C"
	MatchShuntL  MatchElementKind = "shunt_L"
	MatchShuntC  MatchElementKind = "shunt_C"
)

// MatchTopology 命名网络拓扑：L 型、π 型或 T 型。
type MatchTopology string

const (
	MatchTopologyL  MatchTopology = "L"
	MatchTopologyPi MatchTopology = "Pi"
	MatchTopologyT  MatchTopology = "T"
)

// MatchStep 是解中的一元，以相对 Z₀ 的归一化单位表示。
type MatchStep struct {
	Kind       MatchElementKind
	Normalized float64
	Henry      float64
	Farad      float64
	HaveHenry  bool
	HaveFarad  bool
	Label      string
	SmithHint  string
}

// MatchSolution 是将负载送到 MatchZ0 的一种方案：搭建步骤、
// 沿等 r 与等 g 圆的路径，以及越小越优的评分。
type MatchSolution struct {
	ID        string
	Topology  MatchTopology
	Title     string
	Steps     []MatchStep
	PathHint  string
	DesignQ   float64
	Waypoints []Z
	Score     float64
}

// MatchStatus 表示能否给出匹配建议。
type MatchStatus string

const (
	MatchOK         MatchStatus = "ok"
	MatchMatched    MatchStatus = "matched"
	MatchImpossible MatchStatus = "impossible"
)

// MatchAdvice 是 ComputeMatchAdvice 的结果：消息、可选方案列表，
// 以及说明各元件在图上如何移动的定性提示。
type MatchAdvice struct {
	Status      MatchStatus
	Message     string
	Load        Z
	Solutions   []MatchSolution
	Qualitative []string
}

// MatchOptions 选择搜索哪些拓扑及路径采样密度。
type MatchOptions struct {
	Topologies  []MatchTopology
	QDelta      float64
	PathSamples int
}

var matchQualitative = []string{
	"series L: along a constant-r circle toward +x (upper half)",
	"series C: along a constant-r circle toward −x (lower half)",
	"shunt C: along a constant-g circle toward +b",
	"shunt L: along a constant-g circle toward −b",
}

const matchEps = 0.02

func seriesStep(xNorm, z0, omega float64) MatchStep {
	X := xNorm * z0
	if xNorm >= 0 {
		st := MatchStep{
			Kind: MatchSeriesL, Normalized: xNorm,
			Label: "series inductor", SmithHint: "constant r, +x",
		}
		if omega > 0 {
			st.Henry, st.HaveHenry = X/omega, true
		}
		return st
	}
	st := MatchStep{
		Kind: MatchSeriesC, Normalized: xNorm,
		Label: "series capacitor", SmithHint: "constant r, −x",
	}
	if omega > 0 {
		st.Farad, st.HaveFarad = 1/(omega*math.Abs(X)), true
	}
	return st
}

func shuntStep(bNorm, z0, omega float64) MatchStep {
	B := bNorm / z0
	if bNorm >= 0 {
		st := MatchStep{
			Kind: MatchShuntC, Normalized: bNorm,
			Label: "shunt capacitor", SmithHint: "constant g, +b",
		}
		if omega > 0 {
			st.Farad, st.HaveFarad = B/omega, true
		}
		return st
	}
	st := MatchStep{
		Kind: MatchShuntL, Normalized: bNorm,
		Label: "shunt inductor", SmithHint: "constant g, −b",
	}
	if omega > 0 {
		st.Henry, st.HaveHenry = 1/(omega*math.Abs(B)), true
	}
	return st
}

func applySeries(z Z, xAdd float64) Z {
	return Z{R: z.R, X: z.X + xAdd}
}

func applyShunt(z Z, bAdd float64) Z {
	den := z.R*z.R + z.X*z.X
	if den <= 1e-18 {
		return Z{}
	}
	g := z.R / den
	b := -z.X/den + bAdd
	denY := g*g + b*b
	if denY <= 1e-18 {
		return Z{}
	}
	return Z{R: g / denY, X: -b / denY}
}

func matchResidual(z Z) float64 {
	return math.Hypot(z.R-1, z.X)
}

// BuildMatchWaypoints 从负载沿各步行走，在等 r 或等 g 圆上分段采样。
// 调用方可将切片转为 Trace 绘制。
func BuildMatchWaypoints(load Z, steps []MatchStep, samplesPerStep int) []Z {
	if samplesPerStep < 2 {
		samplesPerStep = 8
	}
	pts := []Z{load}
	cur := load
	for _, st := range steps {
		var next Z
		if st.Kind == MatchSeriesL || st.Kind == MatchSeriesC {
			next = applySeries(cur, st.Normalized)
			r := (cur.R + next.R) / 2
			for i := 1; i <= samplesPerStep; i++ {
				t := float64(i) / float64(samplesPerStep)
				pts = append(pts, Z{R: r, X: cur.X + (next.X-cur.X)*t})
			}
		} else {
			next = applyShunt(cur, st.Normalized)
			denA := cur.R*cur.R + cur.X*cur.X
			denB := next.R*next.R + next.X*next.X
			if denA > 1e-18 && denB > 1e-18 {
				ga, ba := cur.R/denA, -cur.X/denA
				gb, bb := next.R/denB, -next.X/denB
				g := (ga + gb) / 2
				for i := 1; i <= samplesPerStep; i++ {
					t := float64(i) / float64(samplesPerStep)
					b := ba + (bb-ba)*t
					denY := g*g + b*b
					pts = append(pts, Z{R: g / denY, X: -b / denY})
				}
			} else {
				pts = append(pts, next)
			}
		}
		cur = next
	}
	if len(pts) > 0 && matchResidual(pts[len(pts)-1]) > matchEps {
		pts = append(pts, MatchZ0)
	}
	return pts
}

func scoreSolution(steps []MatchStep, wp []Z, q float64) float64 {
	s := q * 8
	for _, st := range steps {
		s += math.Abs(st.Normalized) * 1.5
	}
	if len(wp) > 0 {
		s += matchResidual(wp[len(wp)-1]) * 80
	}
	s += float64(len(steps)) * 0.5
	return s
}

func finalizeMatch(id string, topo MatchTopology, title, hint string, steps []MatchStep, q float64, load Z, samples int) MatchSolution {
	wp := BuildMatchWaypoints(load, steps, samples)
	return MatchSolution{
		ID: id, Topology: topo, Title: title, Steps: steps, PathHint: hint,
		DesignQ: q, Waypoints: wp, Score: scoreSolution(steps, wp, q),
	}
}

func solveLA(r, x, z0, omega float64, load Z, samples int) *MatchSolution {
	if !(r > 0 && r < 1-1e-9) {
		return nil
	}
	disc := r * (1 - r)
	if disc < 0 {
		return nil
	}
	root := math.Sqrt(disc)
	xs := -x + root
	if math.Abs(-x-root) < math.Abs(xs) {
		xs = -x - root
	}
	x1 := x + xs
	den := r*r + x1*x1
	if den <= 1e-18 {
		return nil
	}
	bp := x1 / den
	steps := []MatchStep{seriesStep(xs, z0, omega), shuntStep(bp, z0, omega)}
	s := finalizeMatch("L-A", MatchTopologyL, "L · series then shunt", "load → series → shunt → centre",
		steps, math.Abs(x1)/r, load, samples)
	return &s
}

func solveLB(r, x, z0, omega float64, load Z, samples int) *MatchSolution {
	denZ := r*r + x*x
	if denZ <= 1e-18 {
		return nil
	}
	g := r / denZ
	b := -x / denZ
	if !(g > 0 && g < 1-1e-9) {
		return nil
	}
	disc := g * (1 - g)
	if disc < 0 {
		return nil
	}
	root := math.Sqrt(disc)
	bs := -b + root
	if math.Abs(-b-root) < math.Abs(bs) {
		bs = -b - root
	}
	b1 := b + bs
	denY := g*g + b1*b1
	if denY <= 1e-18 {
		return nil
	}
	xp := b1 / denY
	steps := []MatchStep{shuntStep(bs, z0, omega), seriesStep(xp, z0, omega)}
	s := finalizeMatch("L-B", MatchTopologyL, "L · shunt then series", "load → shunt → series → centre",
		steps, math.Abs(b1)/g, load, samples)
	return &s
}

func solvePi(r, x, Q, z0, omega float64, load Z, samples int, tag string) []MatchSolution {
	denZ := r*r + x*x
	if denZ <= 1e-18 {
		return nil
	}
	g := r / denZ
	bL := -x / denZ
	Rp := 1 / g
	qLoad := math.Abs(bL) / math.Max(g, 1e-12)
	qMatch := math.Sqrt(math.Max(Rp, 1/math.Max(Rp, 1e-12)) - 1 + 1e-15)
	qMin := math.Max(math.Max(qLoad, qMatch), 0.05)
	if Q+1e-9 < qMin {
		return nil
	}
	var out []MatchSolution
	for _, sign := range []float64{1, -1} {
		B1 := -bL + sign*Q*g
		mid := applyShunt(load, B1)
		r1, x1 := mid.R, mid.X
		if !(r1 > 1e-9 && r1 < 1-1e-9) {
			continue
		}
		root := math.Sqrt(r1 * (1 - r1))
		for _, xs := range []float64{-x1 + root, -x1 - root} {
			after := applySeries(mid, xs)
			den2 := after.R*after.R + after.X*after.X
			if den2 <= 1e-18 {
				continue
			}
			if math.Abs(after.R/den2-1) > 0.05 {
				continue
			}
			B2 := after.X / den2
			end := applyShunt(after, B2)
			if matchResidual(end) > 0.08 {
				continue
			}
			steps := []MatchStep{shuntStep(B1, z0, omega), seriesStep(xs, z0, omega), shuntStep(B2, z0, omega)}
			id := "Pi-" + tag + "-" + strconv.FormatFloat(sign, 'f', 0, 64)
			out = append(out, finalizeMatch(id, MatchTopologyPi, "π · shunt-series-shunt", "load → shunt → series → shunt → centre",
				steps, Q, load, samples))
		}
	}
	return out
}

func solveT(r, x, Q, z0, omega float64, load Z, samples int, tag string) []MatchSolution {
	if !(r > 1e-9) {
		return nil
	}
	denZ := r*r + x*x
	g := r / denZ
	qLoad := math.Abs(x) / r
	qMatch := math.Sqrt(math.Max(1/math.Max(g, 1e-12), g) - 1 + 1e-15)
	qMin := math.Max(math.Max(qLoad, qMatch), 0.05)
	if Q+1e-9 < qMin {
		return nil
	}
	var out []MatchSolution
	for _, sign := range []float64{1, -1} {
		X1 := -x + sign*Q*r
		mid := applySeries(load, X1)
		denM := mid.R*mid.R + mid.X*mid.X
		if denM <= 1e-18 {
			continue
		}
		gg := mid.R / denM
		bb := -mid.X / denM
		if !(gg > 1e-9 && gg < 1-1e-9) {
			continue
		}
		root := math.Sqrt(gg * (1 - gg))
		for _, bs := range []float64{-bb + root, -bb - root} {
			after := applyShunt(mid, bs)
			if math.Abs(after.R-1) > 0.08 {
				continue
			}
			X2 := -after.X
			end := applySeries(after, X2)
			if matchResidual(end) > 0.08 {
				continue
			}
			steps := []MatchStep{seriesStep(X1, z0, omega), shuntStep(bs, z0, omega), seriesStep(X2, z0, omega)}
			id := "T-" + tag + "-" + strconv.FormatFloat(sign, 'f', 0, 64)
			out = append(out, finalizeMatch(id, MatchTopologyT, "T · series-shunt-series", "load → series → shunt → series → centre",
				steps, Q, load, samples))
		}
	}
	return out
}

func qMinLoad(r, x float64) float64 {
	denZ := r*r + x*x
	if denZ <= 1e-18 || r <= 0 {
		return 1
	}
	g := r / denZ
	bL := -x / denZ
	Rp := 1 / g
	qLoad := math.Abs(bL) / math.Max(g, 1e-12)
	qSeries := math.Abs(x) / r
	qMatch := math.Sqrt(math.Max(math.Max(Rp, 1/math.Max(Rp, 1e-12)), math.Max(r, 1/r)) - 1 + 1e-15)
	return math.Max(math.Max(math.Max(qLoad, qSeries), qMatch), 0.2)
}

func wantsTopology(list []MatchTopology, t MatchTopology) bool {
	if len(list) == 0 {
		return true
	}
	for _, x := range list {
		if x == t {
			return true
		}
	}
	return false
}

func matchFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// InsideUnitDisk 判断归一化阻抗是否落在图表上。
func InsideUnitDisk(z Z) bool {
	g := FromZ(z)
	return g.Inside()
}

// ComputeMatchAdvice 列出在 z0 欧姆下将负载匹配到 MatchZ0 的 L、π、T 方案。
// freqHz 为正时，各步可含亨利或法拉的 L/C 值。
func ComputeMatchAdvice(load Z, z0, freqHz float64, opts MatchOptions) MatchAdvice {
	qual := append([]string{}, matchQualitative...)
	zRe, zIm := load.R, load.X
	samples := opts.PathSamples
	if samples <= 0 {
		samples = 10
	}
	qDelta := opts.QDelta
	if qDelta <= 0 {
		qDelta = 1.5
	}
	if z0 <= 0 {
		z0 = 50
	}

	if !matchFinite(zRe) || !matchFinite(zIm) || zRe <= 0 {
		return MatchAdvice{Status: MatchImpossible, Message: "invalid load (need r>0 on chart)", Load: load, Qualitative: qual}
	}
	den := (zRe+1)*(zRe+1) + zIm*zIm
	gRe := ((zRe-1)*(zRe+1) + zIm*zIm) / den
	gIm := (2 * zIm) / den
	if gRe*gRe+gIm*gIm > 1.0001 {
		return MatchAdvice{Status: MatchImpossible, Message: "load outside unit disk", Load: load, Qualitative: qual}
	}
	if math.Hypot(zRe-1, zIm) < matchEps {
		return MatchAdvice{Status: MatchMatched, Message: "already at match centre", Load: load, Qualitative: qual}
	}

	omega := 0.0
	if freqHz > 0 {
		omega = 2 * math.Pi * freqHz
	}

	var sols []MatchSolution
	if wantsTopology(opts.Topologies, MatchTopologyL) {
		if a := solveLA(zRe, zIm, z0, omega, load, samples); a != nil {
			sols = append(sols, *a)
		}
		if b := solveLB(zRe, zIm, z0, omega, load, samples); b != nil {
			sols = append(sols, *b)
		}
	}
	q0 := qMinLoad(zRe, zIm)
	qs := []float64{q0, q0 + qDelta}
	if wantsTopology(opts.Topologies, MatchTopologyPi) {
		for i, Q := range qs {
			sols = append(sols, solvePi(zRe, zIm, Q, z0, omega, load, samples, "q"+strconv.Itoa(i))...)
		}
	}
	if wantsTopology(opts.Topologies, MatchTopologyT) {
		for i, Q := range qs {
			sols = append(sols, solveT(zRe, zIm, Q, z0, omega, load, samples, "q"+strconv.Itoa(i))...)
		}
	}

	sort.Slice(sols, func(i, j int) bool { return sols[i].Score < sols[j].Score })
	if len(sols) == 0 {
		return MatchAdvice{Status: MatchImpossible, Message: "no L, pi, or T solution", Load: load, Qualitative: qual}
	}
	msg := "L, pi, and T solutions sorted by score"
	if omega <= 0 {
		msg = "no frequency: normalized x and b only"
	}
	return MatchAdvice{Status: MatchOK, Message: msg, Load: load, Solutions: sols, Qualitative: qual}
}

// MatchPathTrace 是操作者选定方案后应用显示的匹配路径迹线。
func MatchPathTrace(waypoints []Z, pal Palette) Trace {
	return Trace{
		Name:   "Match",
		Points: waypoints,
		Color:  pal.Match,
		Style:  pal.MatchStyle,
	}
}

// FormatHenry 为匹配步骤读数写电感值。
func FormatHenry(h float64, ok bool) string {
	if !ok || !matchFinite(h) {
		return unknown
	}
	nH := h * 1e9
	if math.Abs(nH) < 1000 {
		return figure(nH, 1) + " nH"
	}
	return figure(h*1e6, 3) + " µH"
}

// FormatFarad 为匹配步骤读数写电容值。
func FormatFarad(f float64, ok bool) string {
	if !ok || !matchFinite(f) {
		return unknown
	}
	pF := f * 1e12
	if math.Abs(pF) < 1000 {
		return figure(pF, 1) + " pF"
	}
	return figure(f*1e9, 3) + " nF"
}

// StepComponentValue 返回一步的 L 或 C 值，已格式化。
func (st MatchStep) StepComponentValue() string {
	switch st.Kind {
	case MatchSeriesL, MatchShuntL:
		return FormatHenry(st.Henry, st.HaveHenry)
	case MatchSeriesC, MatchShuntC:
		return FormatFarad(st.Farad, st.HaveFarad)
	default:
		return unknown
	}
}
