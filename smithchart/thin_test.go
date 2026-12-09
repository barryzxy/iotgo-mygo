package smithchart

import (
	"math"
	"sort"
	"testing"
)

// TestThinningCutsTheEndsAndKeepsTheMiddle 轴端曲线密集，稀化裁远端档、保中部；
// 圆盘够大则不减。
func TestThinningCutsTheEndsAndKeepsTheMiddle(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0 // 320 盒扣 rim 后圆盘径向 reach
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	full, kept := FineResistance(), thinResistance(FineResistance(), reach, gap)
	if len(kept) >= len(full) {
		t.Fatalf("thinning left all %d rungs standing, so it cut nothing", len(full))
	}
	// 半径中段档须保留，否则等于缩短阶梯而非裁端。
	for _, v := range full {
		if math.Abs(cross(v)) < reach/2 && !has(kept, v) {
			t.Errorf("thinning dropped the resistance %v, %v DIP from the centre", v, math.Abs(cross(v)))
		}
	}
	// 尾段相邻保留档间距须满足 stage 要求。
	for _, toward := range []float64{-1, 1} {
		prev, stage := math.NaN(), 0
		var before float64
		for _, v := range kept {
			a := math.Abs(cross(v))
			if math.Signbit(toward) != math.Signbit(cross(v)) || a < reach*thinEnds {
				continue
			}
			room := float64(gap)
			if level := thinLevel(a, reach); level == stage {
				room = thinRoom(a, reach, gap)
			} else {
				stage = level
			}
			if !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
				t.Errorf("rungs %v and %v stand %.2f DIP apart toward %v, within the %v the stage asks",
					before, v, math.Abs(cross(v)-prev), toward, room)
			}
			prev, before = cross(v), v
		}
	}
	// r=1 必留，顺序与绘制一致。
	if !has(kept, 1) {
		t.Error("thinning dropped the matched resistance")
	}
	for i := 1; i < len(kept); i++ {
		if kept[i] <= kept[i-1] {
			t.Errorf("thinning left %v after %v, so the ladder is no longer in order", kept[i], kept[i-1])
		}
	}
	// 重复稀化应不变。
	if again := thinResistance(kept, reach, gap); !sameLadder(again, kept) {
		t.Errorf("thinning twice leaves %v, want what the first pass kept", again)
	}
	// 大圆盘保留全阶梯。
	if wide := thinResistance(full, 4000, gap); !sameLadder(wide, full) {
		t.Errorf("on a disk of 4000 DIP the ladder thinned to %v, want every rung kept", wide)
	}
}

// TestThinningArcsKeepsBothHalvesOfTheLadder 电抗稀化两侧独立，镜像成对保留。
func TestThinningArcsKeepsBothHalvesOfTheLadder(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(x float64) float64 { return (x*x - 1) / (x*x + 1) * reach }
	full, kept := FineReactance(), thinReactance(FineReactance(), reach, gap)
	if len(kept) >= len(full) {
		t.Fatalf("thinning left all %d arcs standing, so it cut nothing", len(full))
	}
	standing := map[float64]bool{}
	for _, v := range kept {
		standing[v] = true
	}
	for _, v := range kept {
		if !standing[-v] {
			t.Errorf("thinning kept the arc %v and gave up its mirror", v)
		}
	}
	for _, v := range full {
		if math.Abs(cross(v)) < reach/2 && !standing[v] {
			t.Errorf("thinning dropped the reactance %v, %v DIP from the centre", v, math.Abs(cross(v)))
		}
	}
	// 四个尾段 crowds 各自满足 stage 间距。
	for _, half := range []float64{-1, 1} {
		for _, toward := range []float64{-1, 1} {
			prev, stage := math.NaN(), 0
			var before float64
			for _, v := range kept {
				a := math.Abs(cross(v))
				if math.Signbit(half) != math.Signbit(v) || math.Signbit(toward) != math.Signbit(cross(v)) ||
					a < reach*thinEnds {
					continue
				}
				room := float64(gap)
				if level := thinLevel(a, reach); level == stage {
					room = thinRoom(a, reach, gap)
				} else {
					stage = level
				}
				if !math.IsNaN(prev) && math.Abs(cross(v)-prev) < room {
					t.Errorf("arcs %v and %v stand %.2f DIP apart, within the %v the stage asks",
						before, v, math.Abs(cross(v)-prev), room)
				}
				prev, before = cross(v), v
			}
		}
	}
}

// TestThinningIsAskedForAndReachesBothNets 须显式 Thin，两网（含导纳）同裁。
func TestThinningIsAskedForAndReachesBothNets(t *testing.T) {
	pal := flatPalette()
	d := disk{CX: 160, CY: 160, R: 40} // 小盘装不下全阶梯
	plain := newChart(Props{Grid: Grid{Density: DensityFine}})
	if got := plain.resistance(pal, d); !sameLadder(got, FineResistance()) {
		t.Errorf("a chart that said nothing about thinning draws %d rungs, want the whole ladder", len(got))
	}
	if got := plain.reactance(pal, d); !sameLadder(got, FineReactance()) {
		t.Errorf("a chart that said nothing about thinning draws %d arcs, want the whole ladder", len(got))
	}
	thin := newChart(Props{Grid: Grid{Density: DensityFine, Thin: true, Admittance: true, AdmittanceDensity: DensityFine}})
	if got := thin.resistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("a chart asked to thin its rings drew %d of them, want the crowded ends cut", len(got))
	}
	if got := thin.reactance(pal, d); len(got) >= len(FineReactance()) {
		t.Errorf("a chart asked to thin its arcs drew %d of them, want the crowded ends cut", len(got))
	}
	if got := thin.admittanceResistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("the second net drew %d rings on a chart asked to thin them", len(got))
	}
	if got := thin.admittanceReactance(pal, d); len(got) >= len(FineReactance()) {
		t.Errorf("the second net drew %d arcs on a chart asked to thin them", len(got))
	}
	// 自定义阶梯同样可稀化。
	listed := newChart(Props{Grid: Grid{Resistance: FineResistance(), Thin: true}})
	if got := listed.resistance(pal, d); len(got) >= len(FineResistance()) {
		t.Errorf("a chart given its own ladder thinned none of it: %v", got)
	}
}

// TestThinningGradesTheRoomByStages 尾段 room 按 stage 倍增分级，非一刀切。
func TestThinningGradesTheRoomByStages(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	// 首 band 为一字高，末 band 为 2^(levels-1) 倍。
	if got := thinRoom(reach*thinEnds, reach, gap); got != float64(gap) {
		t.Errorf("the first band asks for %v, want one figure of room", got)
	}
	if got := thinRoom(reach, reach, gap); got != float64(gap)*(1<<(thinLevels-1)) {
		t.Errorf("the last band asks for %v, want %v", got, float64(gap)*(1<<(thinLevels-1)))
	}
	kept := thinResistance(FineResistance(), reach, gap)
	cut := 0
	for _, v := range FineResistance() {
		a := math.Abs(cross(v))
		if has(kept, v) || a < reach*thinEnds {
			continue
		}
		near := cross(v) < 0
		prev := math.Inf(-1)
		for _, k := range kept {
			if (cross(k) < 0) != near {
				continue
			}
			if ka := math.Abs(cross(k)); ka <= a && ka > prev {
				prev = ka
			}
		}
		if room := thinRoom(a, reach, gap); a-prev >= float64(gap) && a-prev < room {
			cut++
		}
	}
	if cut == 0 {
		t.Error("nothing is given up for the room of its stage, so the tails are cut once rather than graded")
	}
}

// TestThinningRestartsEachStage 每 stage 首档仅需一字间距，非整段加倍 room。
func TestThinningRestartsEachStage(t *testing.T) {
	gap := figureGap(flatPalette())
	const reach = 117.0
	cross := func(r float64) float64 { return (r - 1) / (r + 1) * reach }
	full, kept := FineResistance(), thinResistance(FineResistance(), reach, gap)
	standing := map[float64]bool{}
	for _, v := range kept {
		standing[v] = true
	}
	for _, toward := range []float64{-1, 1} {
		tail := []float64{}
		for _, v := range full {
			if math.Signbit(toward) == math.Signbit(cross(v)) && math.Abs(cross(v)) >= reach*thinEnds {
				tail = append(tail, v)
			}
		}
		sort.Slice(tail, func(i, j int) bool {
			return math.Abs(cross(tail[i])) < math.Abs(cross(tail[j]))
		})
		opened, stage := 0, 0
		prev := math.Inf(-1)
		for _, v := range tail {
			a, level := math.Abs(cross(v)), thinLevel(math.Abs(cross(v)), reach)
			if standing[v] {
				if level > stage {
					opened++
				}
				prev, stage = a, level
				continue
			}
			if level > stage && a-prev >= float64(gap) {
				t.Errorf("the ladder gives up %v, which opens stage %d %.2f DIP past the rung kept before it: the stage should begin where it is, not a stage's room on",
					v, level, a-prev)
			}
		}
		if opened == 0 {
			t.Errorf("toward %v no stage opens on a rung of its own, so the tails are still cut once", toward)
		}
	}
}
