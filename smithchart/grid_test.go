package smithchart

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// TestRingsReadBackWhatTheyAreNamed 环上任意点读回应与其标称阻/抗值一致。
func TestRingsReadBackWhatTheyAreNamed(t *testing.T) {
	for _, r := range DefaultResistance() {
		c, ok := ResistanceRing(r)
		if !ok {
			t.Fatalf("no ring for a resistance of %v", r)
		}
		// 避开端点接沿处（开路点无量阻）。
		for _, at := range []float64{math.Pi / 4, math.Pi / 2, math.Pi, 3 * math.Pi / 2, 7 * math.Pi / 4} {
			g := c.At(at)
			if !g.Inside() {
				t.Errorf("resistance %v, a quarter of the way round: %v is off the disk", r, g)
				continue
			}
			if z := g.Z(); math.Abs(z.R-r) > 1e-9*math.Max(1, r) {
				t.Errorf("resistance %v's ring reads %v at %v", r, z.R, g)
			}
		}
	}
	for _, x := range DefaultReactance() {
		a, ok := ReactanceRing(x)
		if !ok {
			t.Fatalf("no arc for a reactance of %v", x)
		}
		for i := range 19 {
			g := a.At(float64(i+1) / 20)
			if !g.Inside() {
				t.Errorf("reactance %v: %v is off the disk", x, g)
				continue
			}
			if z := g.Z(); math.Abs(z.X-x) > 1e-9*math.Abs(x) {
				t.Errorf("reactance %v's arc reads %v at %v", x, z.X, g)
			}
		}
		// 弧端起於开路、止于圆边内侧。
		if start := a.At(0); !nearly(start.Re, 1) || !nearly(start.Im, 0) {
			t.Errorf("reactance %v's arc begins at %v, not the open circuit", x, start)
		}
		if m := a.At(1).Magnitude(); math.Abs(m-1) > 1e-12 {
			t.Errorf("reactance %v's arc ends %v from the centre, off the edge", x, m)
		}
	}
}

// TestReactanceArcTakesTheShorterWayRound 电抗圆心在盘外，只绘盘内较短弧段。
func TestReactanceArcTakesTheShorterWayRound(t *testing.T) {
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		sweep := a.Sweep()
		if math.Abs(sweep) >= math.Pi {
			t.Errorf("reactance %v sweeps %v, which is no arc on the disk", x, sweep)
		}
		// 感抗在轴上、容抗在轴下，不可镜像辩解。
		for i := range 9 {
			g := a.At(float64(i+1) / 10)
			if g.Im*x <= 0 {
				t.Errorf("reactance %v's arc is under the axis at %v", x, g)
				break
			}
		}
		// 弧中点须深入盘内，非贴边绕背。
		mid := a.At(0.5)
		if m := mid.Magnitude(); m > 0.99 {
			t.Errorf("reactance %v's arc turns through %v, off the edge of the disk", x, mid)
		}
	}
}

// TestArcCurvesKeepToTheCircleTheyStandFor 弧切成至多四段三次贝塞尔，中点须贴圆。
func TestArcCurvesKeepToTheCircleTheyStandFor(t *testing.T) {
	check := func(cx, cy, r, from, sweep float64, name string) {
		want := int(math.Ceil(math.Abs(sweep) / (math.Pi / 2)))
		if want < 1 {
			want = 1
		}
		got := 0
		forSeg(cx, cy, r, from, sweep, func(p0, c1, c2, p3 Gamma) {
			got++
			at := cubicAt(p0, c1, c2, p3, 0.5)
			mid := bisect(cx, cy, r, p0, p3)
			if d := math.Hypot(at.Re-mid.Re, at.Im-mid.Im); d > r*1e-3 {
				t.Errorf("%s: a curve's middle is %v off the circle, in %d curves", name, d, got)
			}
		})
		if got != want {
			t.Errorf("%s is cut into %d curves, want %d", name, got, want)
		}
	}
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		check(a.CX, a.CY, a.R, a.From, a.Sweep(), formatValue(x))
	}
	for _, r := range DefaultResistance() {
		c, _ := ResistanceRing(r)
		check(c.CX, c.CY, c.R, 0, 2*math.Pi, formatValue(r))
	}
	// 圆边也分四段，描边半径须准确否则读点内缩。
	var worst float64
	forSeg(0, 0, 1, 0, 2*math.Pi, func(p0, c1, c2, p3 Gamma) {
		for _, f := range []float64{0.2, 0.5, 0.8} {
			if d := math.Abs(cubicAt(p0, c1, c2, p3, f).Magnitude() - 1); d > worst {
				worst = d
			}
		}
	})
	if worst > 1e-3 {
		t.Errorf("the disk's edge runs %v of its radius off the circle", worst)
	}
	// 整环恰为四段。
	if n := curveCount(0, 0, 1, 0, 2*math.Pi); n != 4 {
		t.Errorf("a ring is cut into %d curves, want four", n)
	}
}

// curveCount 返回弧被切成的三次曲线段数。
func curveCount(cx, cy, r, from, sweep float64) int {
	n := 0
	forSeg(cx, cy, r, from, sweep, func(Gamma, Gamma, Gamma, Gamma) { n++ })
	return n
}

// TestNoRingForAValueThatIsNone 无环映射值返回 none，避免 NaN 进路径。
func TestNoRingForAValueThatIsNone(t *testing.T) {
	if _, ok := ResistanceRing(-1); ok {
		t.Error("a negative resistance rings the chart")
	}
	if _, ok := ResistanceRing(math.NaN()); ok {
		t.Error("no resistance rings the chart")
	}
	if _, ok := ResistanceRing(math.Inf(1)); ok {
		t.Error("an endless resistance rings the chart")
	}
	if _, ok := ReactanceRing(0); ok {
		t.Error("no reactance is an arc rather than the axis")
	}
	if _, ok := ReactanceRing(math.Inf(1)); ok {
		t.Error("an endless reactance is an arc")
	}
	if _, ok := VSWRCircle(1); ok {
		t.Error("a matched load is a ring rather than the centre")
	}
	if _, ok := VSWRCircle(0.4); ok {
		t.Error("a ratio below one rings the chart")
	}
	// R=0 即圆边本身，标为短路。
	c, ok := ResistanceRing(0)
	if !ok || c.R != 1 || c.CX != 0 {
		t.Errorf("a dead short rings %v, want the disk's own edge", c)
	}
	if g := ResistanceLabel(0); !nearly(g.Re, -1) {
		t.Errorf("the short is numbered at %v", g)
	}
}

// TestRimScaleMarksAndNumbers rim 波长刻度与读数同映射，刻度数同印刷图。
func TestRimScaleMarksAndNumbers(t *testing.T) {
	marks := RimTicks(rimStep, rimLabel)
	if len(marks) != 250 {
		t.Fatalf("the scale carries %d marks, want one every 0.002 of a half wavelength", len(marks))
	}
	// 起於左缘短路处。
	if marks[0].Label != "0.00" {
		t.Errorf("the scale begins at %q", marks[0].Label)
	}
	if g := At(marks[0].Angle, 1); !nearly(g.Re, -1) {
		t.Errorf("the first mark stands at %v, not the short circuit", g)
	}
	numbered := 0
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		numbered++
		want, err := strconv.ParseFloat(strings.Replace(m.Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the scale is numbered %q", m.Label)
		}
		if got := WavelengthsToGenerator(At(m.Angle, 1)); math.Abs(got-want) > 1e-12 {
			t.Errorf("the mark numbered %s reads back as %v", m.Label, got)
		}
	}
	if numbered != 50 {
		t.Errorf("the scale numbers %d of its marks, want one every 0.01", numbered)
	}
	// 无步长或标数密于刻度的参数应得空刻度。
	if len(RimTicks(0, 0.1)) != 0 {
		t.Error("a scale of no step marks the rim")
	}
	if len(RimTicks(0.2, 0.1)) != 0 {
		t.Error("a scale numbered oftener than it is marked")
	}
}

// TestRingsAreNumberedWhereTheyAreRead 数字标在可读位置：阻环过轴处，抗弧离开路端。
func TestRingsAreNumberedWhereTheyAreRead(t *testing.T) {
	for _, r := range DefaultResistance() {
		got, want := ResistanceLabel(r), FromZ(Z{R: r})
		if !nearly(got.Re, want.Re) || !nearly(got.Im, want.Im) {
			t.Errorf("resistance %v is numbered at %v, where its own value stands", r, got)
		}
	}
	for _, x := range DefaultReactance() {
		a, _ := ReactanceRing(x)
		g := ReactanceLabel(x)
		if m := g.Magnitude(); m >= 1 || m < 0.8 {
			t.Errorf("reactance %v is numbered %v out, off the arc it names", x, m)
		}
		// 须落在圆心至弧远端射线上。
		end := a.At(1)
		if d := end.Re*g.Im - end.Im*g.Re; math.Abs(d) > 1e-12 {
			t.Errorf("reactance %v is numbered aside from its own arc", x)
		}
	}
}

// TestDensityLaddersGetPlainerAndBusier Density 为阶梯预设；零值为默认非最疏。
func TestDensityLaddersGetPlainerAndBusier(t *testing.T) {
	if got := DensityStandard.Resistance(); !sameLadder(got, DefaultResistance()) {
		t.Errorf("the standard resistance ladder is %v, want what a chart has always carried", got)
	}
	if got := DensityStandard.Reactance(); !sameLadder(got, DefaultReactance()) {
		t.Errorf("the standard reactance ladder is %v, want what a chart has always carried", got)
	}
	// coarse 仅保留匹配点附近少数环弧。
	if got := DensityCoarse.Resistance(); !sameLadder(got, []float64{0.5, 1, 2}) {
		t.Errorf("a coarse chart draws %v of its resistance rings", got)
	}
	if got := DensityCoarse.Reactance(); !sameLadder(got, []float64{-2, -1, 1, 2}) {
		t.Errorf("a coarse chart draws %v of its reactance arcs", got)
	}
	// fine 同密网阶梯。
	if got := DensityFine.Resistance(); !sameLadder(got, FineResistance()) {
		t.Errorf("a fine chart draws %v, want the ladder its dense net carries", got)
	}
	if got := DensityFine.Reactance(); !sameLadder(got, FineReactance()) {
		t.Errorf("a fine chart draws %v of its arcs, want the ladder its dense net carries", got)
	}
	// Off 返回空切片非 nil，避免误回落默认环。
	if got := DensityOff.Resistance(); got == nil || len(got) != 0 {
		t.Errorf("a grid switched off returns %v, want a list that is empty rather than none", got)
	}
	if got := DensityOff.Reactance(); got == nil || len(got) != 0 {
		t.Errorf("a grid switched off returns %v of its arcs, want a list that is empty", got)
	}
	for _, d := range []Density{DensityStandard, DensityCoarse, DensityFine, DensityOff} {
		for _, v := range d.Resistance() {
			if _, ok := ResistanceRing(v); !ok {
				t.Errorf("density %v asks for a resistance of %v, which has no ring", d, v)
			}
		}
		for _, v := range d.Reactance() {
			if _, ok := ReactanceRing(v); !ok {
				t.Errorf("density %v asks for a reactance of %v, which has no arc", d, v)
			}
		}
	}
}

// sameLadder 判断两阶梯值与顺序是否相同。
func sameLadder(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestQArcsReadBackTheirQuality Q 弧上 |X|/R 恒定，两端为短路/开路。
func TestQArcsReadBackTheirQuality(t *testing.T) {
	for _, q := range DefaultQ() {
		a, ok := QCircle(q)
		if !ok {
			t.Fatalf("no arc for a quality of %v", q)
		}
		for i := range 19 {
			g := a.At(float64(i+1) / 20)
			if !g.Inside() {
				t.Errorf("quality %v: %v is off the disk", q, g)
				continue
			}
			if z := g.Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q {
				t.Errorf("quality %v's arc reads %v of a quality at %v", q, math.Abs(z.X)/z.R, g)
			}
		}
		// 两端在轴上磁盘两侧，经上弧（感性）连接。
		if end := a.At(0); !nearly(end.Re, -1) || !nearly(end.Im, 0) {
			t.Errorf("quality %v's arc begins at %v, not the short circuit", q, end)
		}
		if end := a.At(1); !nearly(end.Re, 1) || !nearly(end.Im, 0) {
			t.Errorf("quality %v's arc ends at %v, not the open circuit", q, end)
		}
		if top := a.At(0.5); top.Im <= 0 {
			t.Errorf("quality %v's arc runs under the axis it is drawn above", q)
		}
		// 同 Q 容性为其镜象，无需第二族曲线。
		if z := a.At(0.5).Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q || z.X < 0 {
			t.Errorf("quality %v's arc runs the wrong way about its axis", q)
		}
		mirror := Arc{CX: a.CX, CY: -a.CY, R: a.R, From: -a.To, To: -a.From}
		if z := mirror.At(0.5).Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q || z.X > 0 {
			t.Errorf("quality %v's mirrored arc reads %v of a capacitive quality", q, z)
		}
		// 数字标于弧顶过虚轴处。
		label := QLabel(q)
		if !nearly(label.Re, 0) || label.Im <= 0 || !label.Inside() {
			t.Errorf("quality %v is numbered at %v, off the top of its own arc", q, label)
		}
		if z := label.Z(); math.Abs(math.Abs(z.X)/z.R-q) > 1e-9*q {
			t.Errorf("quality %v is numbered %v away from its own reading", q, math.Abs(z.X)/z.R)
		}
		// 较大 Q 弧更靠外，避免数字重叠。
		if q != DefaultQ()[0] && QLabel(q).Im <= QLabel(prevQ(q)).Im {
			t.Errorf("quality %v is numbered no further out than the one below it", q)
		}
	}
	// Q=0 为轴非弧；无穷 Q 无弧无标。
	if _, ok := QCircle(0); ok {
		t.Error("no quality is an arc rather than the axis")
	}
	if _, ok := QCircle(math.Inf(1)); ok {
		t.Error("an endless quality is an arc")
	}
	if g := QLabel(math.Inf(1)); g != (Gamma{}) {
		t.Errorf("an endless quality is numbered at %v", g)
	}
}

// prevQ 返回 DefaultQ 阶梯中紧邻内侧的 Q 值。
func prevQ(q float64) float64 {
	set := DefaultQ()
	for i, v := range set {
		if v == q && i > 0 {
			return set[i-1]
		}
	}
	return q
}

// cubicAt 求三次贝塞尔在参数 t 处的点。
func cubicAt(p0, c1, c2, p3 Gamma, t float64) Gamma {
	u := 1 - t
	a := u * u * u
	b := 3 * u * u * t
	c := 3 * u * t * t
	d := t * t * t
	return Gamma{
		Re: a*p0.Re + b*c1.Re + c*c2.Re + d*p3.Re,
		Im: a*p0.Im + b*c1.Im + c*c2.Im + d*p3.Im,
	}
}

// bisect 求圆上两点间短弧中点（回到半径上）。
func bisect(cx, cy, r float64, a, b Gamma) Gamma {
	mx := (a.Re - cx + b.Re - cx) / 2
	my := (a.Im - cy + b.Im - cy) / 2
	d := math.Hypot(mx, my)
	if d == 0 {
		return Gamma{Re: cx + r, Im: cy}
	}
	return Gamma{Re: cx + mx/d*r, Im: cy + my/d*r}
}
