package smithchart

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// onPlane 用图上绘制点表示阻抗，测 sweep 走向而非采样值。
func onPlane(re, im float64) Z { return Gamma{Re: re, Im: im}.Z() }

// snapAt 在 320 盒展示 Chart，圆半径 160，拉拽阈约为平面 1/12。
func snapAt(t *testing.T, props Props, x, y float32) View {
	var v View
	props.View = &v
	props.Label = "Feeder"
	tt, _, _ := chartTester(t, 320, 320, props)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	return v
}

// TestPointerSnapsToTheCrossingItStandsNear 吸附最近网格交点；
// 超出阈则读指针原处；未开 snap 则精确取点。
func TestPointerSnapsToTheCrossingItStandsNear(t *testing.T) {
	// 网格自交 1+j1 画在 192,96。
	snap := Props{Snap: Snap{Grid: true}}
	// 交点下 3 DIP 仍应吸附。
	if v := snapAt(t, snap, 192, 99); !nearly(v.Picked.R, 1) || !nearly(v.Picked.X, 1) {
		t.Errorf("3 DIP off the 1 + j1 crossing reads %v, want the crossing", v.Picked)
	}
	// 离交点 14 DIP 超出约 12 DIP 标度，电抗恢复指针值。
	if v := snapAt(t, snap, 192, 110); nearly(v.Picked.X, 1) || math.Abs(v.Picked.X-1) < 0.01 {
		t.Errorf("14 DIP off the crossing still reads %v, want the place it stands on", v.Picked)
	}
	// 无 snap 时同像素约为 0.97，非交点值。
	if v := snapAt(t, Props{}, 192, 99); nearly(v.Picked.X, 1) {
		t.Errorf("a chart with no snap asked for rounded its own place to %v", v.Picked)
	} else if math.Abs(v.Picked.X-0.971) > 1e-3 {
		t.Errorf("3 DIP under the crossing reads %v, want the plain 0.97 or so", v.Picked)
	}
}

// TestOnlyTheCurvesOnTheDiskSnap 仅已画曲线可吸附；轴亦须绘出才生效。
func TestOnlyTheCurvesOnTheDiskSnap(t *testing.T) {
	// 0.2 环与轴交附近约 53,166。
	const x, y = 53, 166
	with := snapAt(t, Props{Snap: Snap{Grid: true}, Labels: Labels{Axis: true}}, x, y)
	if !nearly(with.Picked.R, 0.2) || !nearly(with.Picked.X, 0) {
		t.Errorf("the drawn axis gave %v, want the 0.2 it is crossed at", with.Picked)
	}
	// 无轴则零电抗无落点，保持指针读数。
	without := snapAt(t, Props{Snap: Snap{Grid: true}}, x, y)
	if math.Abs(without.Picked.X) < 1e-3 {
		t.Errorf("a chart that draws no axis read %v, pulled onto a line that is not there", without.Picked)
	}
	// 未画该环的 coarse 网不应吸附到 0.2。
	coarse := snapAt(t, Props{
		Snap:   Snap{Grid: true},
		Labels: Labels{Axis: true},
		Grid:   Grid{Density: DensityCoarse},
	}, x, y)
	if math.Abs(coarse.Picked.X) < 1e-3 {
		t.Errorf("a coarse net read %v, crossed on a ring it never strokes", coarse.Picked)
	}
}

// TestThinGivesUpTheCrossingsItCut 稀化裁掉的环不应成为吸附目标。
func TestThinGivesUpTheCrossingsItCut(t *testing.T) {
	reach, gap := float32(160), figureGap(flatPalette())
	kept := thinResistance(FineResistance(), reach, gap)
	props := Props{
		Snap:   Snap{Grid: true},
		Labels: Labels{Axis: true},
		Grid:   Grid{Density: DensityFine, Thin: true},
	}
	pulled, cut := 0, 0
	for _, r := range FineResistance() {
		if slices.Contains(kept, r) {
			continue
		}
		cut++
		v := snapAt(t, props, 160+float32((r-1)/(r+1))*reach, 153)
		if !v.Shown {
			continue
		}
		if nearly(v.Picked.R, r) && math.Abs(v.Picked.X) < 1e-6 {
			t.Errorf("the pointer near the cut ring %v reads it as %v, which is on the disk nowhere", r, v.Picked)
		}
		// 若仍吸附，应落到轴上交叉而非任意平面点。
		if math.Abs(v.Place().Im) < 1e-9 {
			pulled++
		}
	}
	if cut == 0 {
		t.Fatal("thinning cut nothing, so the crowded ends were never asked about")
	}
	if pulled == 0 {
		t.Error("no pointer near a cut rung was pulled anywhere, so this proves nothing about what it may pull to")
	}
}

// TestPointerSnapsToTheSweepItPassesOver 过 sweep 时吸附线上点而非最近采样点。
func TestPointerSnapsToTheSweepItPassesOver(t *testing.T) {
	sweep := Trace{Name: "Feeder", Points: []Z{onPlane(-0.2, 0.2), onPlane(0.6, 0.2)}}
	props := Props{Snap: Snap{Trace: true}, Traces: []Trace{sweep}}
	// Im=0.2 在 y=128，下偏 5 DIP 应贴线。
	if v := snapAt(t, props, 192, 133); !nearly(v.Place().Re, 0.2) || !nearly(v.Place().Im, 0.2) {
		t.Errorf("5 DIP under the sweep reads the place %+v, want the line it is under", v.Place())
	}
	// 远 20 DIP 不应仍贴线。
	if v := snapAt(t, props, 192, 148); math.Abs(v.Place().Im-0.2) < 0.01 {
		t.Errorf("20 DIP under the sweep still pulls to %+v", v.Place())
	}
	// 松手应上报吸附后的平面点。
	var view View
	tt, _, got := chartTester(t, 320, 320, Props{
		View: &view, Snap: Snap{Trace: true}, Traces: []Trace{sweep}, Label: "Feeder",
	})
	tt.ClickAt(ui.Point{X: 192, Y: 133})
	tt.Frame()
	want := onPlane(0.2, 0.2)
	if p := got(); len(p) != 1 || !nearly(p[0].R, want.R) || !nearly(p[0].X, want.X) {
		t.Errorf("letting go on the sweep told the app %v, want the line's own %v", p, want)
	}
}

// TestNoSnapAcrossWhereASweepRunsOff 未绘线段上不吸附，不跨越断点。
func TestNoSnapAcrossWhereASweepRunsOff(t *testing.T) {
	sweep := Trace{Points: []Z{onPlane(-0.5, 0.3), {R: -0.5}, onPlane(0.5, 0.3), onPlane(0.5, -0.3)}}
	// 首末点若直连会过 160,107，实际仅有远处 0.5 段。
	v := snapAt(t, Props{Snap: Snap{Trace: true}, Traces: []Trace{sweep}}, 160, 107)
	if math.Abs(v.Place().Im-0.3) < 0.01 {
		t.Errorf("the sweep's gap was bridged for the pointer, reading %+v", v.Place())
	}
}

// TestTheSweepOutPullsBeforeTheGridDoes 近 sweep 时优先贴线而非更近交点。
func TestTheSweepOutPullsBeforeTheGridDoes(t *testing.T) {
	// 1+j1 交点在 192,96，本线在其下约 3 DIP。
	sweep := Trace{Points: []Z{onPlane(0.1, 0.43), onPlane(0.3, 0.43)}}
	line := snapAt(t, Props{Snap: Snap{Trace: true, Grid: true}, Traces: []Trace{sweep}}, 192, 96)
	if !nearly(line.Place().Im, 0.43) {
		t.Errorf("near both, the pointer read %+v, want the sweep it is under rather than the crossing", line.Place())
	}
	// 仅网格 snap 时同点应读交点。
	net := snapAt(t, Props{Snap: Snap{Grid: true}, Traces: []Trace{sweep}}, 192, 96)
	if !nearly(net.Picked.R, 1) || !nearly(net.Picked.X, 1) {
		t.Errorf("with only the net asked for, the crossing reads %v", net.Picked)
	}
}

// TestSnapFollowsTheTurnedAndZoomedDisk 阈按圆盘平面计量，随旋转缩放不变性。
func TestSnapFollowsTheTurnedAndZoomedDisk(t *testing.T) {
	props := Props{Snap: Snap{Grid: true}, Rotate: 180, Scale: 2}
	// 转 180° 且 2× 后 1+j1 交点在 96,288；偏 6 DIP 仍吸附。
	if v := snapAt(t, props, 96, 294); !nearly(v.Picked.R, 1) || !nearly(v.Picked.X, 1) {
		t.Errorf("6 DIP off the crossing a turned chart paints there reads %v", v.Picked)
	}
	// 偏 15 DIP 超出对半径 320 圆盘的 12 DIP 阈。
	if v := snapAt(t, props, 96, 303); nearly(v.Place().Im, 0.4) {
		t.Error("the pull was sized to the box the chart was measured in, not the disk it is drawn on")
	}
}

// TestAdmittanceCrossingsPullToo 导纳网交点亦可吸附，读绘制点非曲线标值。
func TestAdmittanceCrossingsPullToo(t *testing.T) {
	// 0.2 电导与 0.2 电纳交点对应阻抗 2.5-j2.5；
	// 阻抗网最近交点约远 9 DIP。
	at := func(admittance bool) View {
		return snapAt(t, Props{
			Snap: Snap{Grid: true},
			Grid: Grid{Density: DensityCoarse, Admittance: admittance, AdmittanceDensity: DensityStandard},
		}, 259, 203)
	}
	if v := at(true); !nearly(v.Picked.R, 2.5) || !nearly(v.Picked.X, -2.5) {
		t.Errorf("the second net's crossing reads %v, want the 2.5 - j2.5 painted there", v.Picked)
	}
	if v := at(false); nearly(v.Picked.X, -2.5) {
		t.Errorf("a chart with no second net pulled onto its crossing anyway, reading %v", v.Picked)
	}
}

// TestArrowsWalkPastWhatThePointerSnapsTo 开 snap 时方向键仍逐步移动平面点。
func TestArrowsWalkPastWhatThePointerSnapsTo(t *testing.T) {
	var view View
	tt, _, _ := chartTester(t, 320, 320, Props{
		View: &view, Snap: Snap{Trace: true, Grid: true}, Label: "Feeder",
	})
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 192, Y: 96})
	tt.Frame()
	if !nearly(view.Place().Re, 0.2) {
		t.Fatalf("the pointer did not reach the crossing, reading %+v", view.Place())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !nearly(view.Place().Re, 0.22) || !nearly(view.Place().Im, 0.4) {
		t.Errorf("one step right from a crossing reads %+v, want the step rather than the pull", view.Place())
	}
}
