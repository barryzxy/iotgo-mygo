package smithchart

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// 密网是印刷版图在命名环之间所绘者：曲线靠向圆盘边缘时刻度变密，
// 供测量读数。vue 按组制表，每组用另一族的一环作 mask 裁至圆盘内。
// 那些 mask 无法归纳为通用规则，也不必如此：制表给出的是数值阶梯，此处保留的即是。

// band 是密阶梯上的一段：从 from 起按 step 递增至 to（含）。
type band struct {
	from, to, step float64
}

// rungs 将多段 band 展开为有序数值列，并去掉二进制步长反复相加的舍入痕迹。
// 两档相接处只保留一个值。
func rungs(bands []band) []float64 {
	var out []float64
	for _, b := range bands {
		for i := 0; ; i++ {
			v := math.Round((b.from+float64(i)*b.step)*100) / 100
			if v > b.to {
				break
			}
			if n := len(out); n > 0 && out[n-1] == v {
				continue
			}
			out = append(out, v)
		}
	}
	return out
}

// FineResistance 是密网绘制用的电阻阶梯：靠短路处百分之一欧一档，
// 至匹配点前二十分之一，再往外更疏，与彼处环间距一致。
// 对应 vue-smith-chart 细层每带合并为一步，含该页表列全部数值。
func FineResistance() []float64 {
	return rungs([]band{
		{0.01, 0.05, 0.01},
		{0.05, 1, 0.05},
		{1, 2, 0.1},
		{2, 5, 0.5},
		{5, 10, 1},
		{10, 20, 2},
		{20, 50, 10},
	})
}

// FineReactance 是电抗弧的同类阶梯，轴两侧各一套。
// 在弧近实轴易被误认为实轴处截止：电抗 50 绘成图缘与开路，不再读数。
func FineReactance() []float64 {
	pos := rungs([]band{
		{0.05, 1, 0.05},
		{1, 2, 0.1},
		{2, 5, 0.5},
		{5, 10, 1},
		{10, 20, 5},
	})
	out := make([]float64, 0, 2*len(pos))
	for i := len(pos) - 1; i >= 0; i-- {
		out = append(out, -pos[i])
	}
	return append(out, pos...)
}

// paintFine 以较淡线宽在命名网格下绘制密网，使调用方读数的环仍突出。
//
// 裁剪仅使用整圆盘面。两电阻圆之间的带状裁剪虽直觉合理却不对：
// 那些圆并非按反射远近嵌套，每条均到右缘开路，匹配点以下者还把中心包在内，
// 按两命名环之间裁剪会把环擦掉而非修齐。vue 能成立是因各组手选 mask，
// 细层中该部分无法沿用。
//
// 图表要求疏化阶梯时沿用该规则：在此应用而非按组手选；
// 密网在轴两端最挤处向彼处表到百分之一。
func (ch *chart) paintFine(p *ui.Painter, pal Palette, d disk) {
	if !ch.props.Labels.FineGrid {
		return
	}
	face := &ui.Path{}
	circle(face, d, Circle{R: 1})
	p.ClipPath(face, func() {
		rungs, arcs := FineResistance(), FineReactance()
		if ch.props.Grid.Thin {
			gap := figureGap(pal)
			rungs, arcs = thinResistance(rungs, d.R, gap), thinReactance(arcs, d.R, gap)
		}
		path := &ui.Path{}
		for _, v := range rungs {
			if c, ok := ResistanceRing(v); ok {
				circle(path, d, c)
			}
		}
		for _, v := range arcs {
			if a, ok := ReactanceRing(v); ok {
				arc(path, d, a)
			}
		}
		p.StrokePath(path, max(pal.FineWidth, 0.5), pal.Fine)
	})
}
