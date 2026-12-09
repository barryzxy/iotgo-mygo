package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GridKind 选择节点下方绘制的背景图案。
type GridKind int

// 画布背景图案；GridNone 为零值，编辑器未指定时保留原有素背景。
const (
	GridNone GridKind = iota
	GridDots
	GridLines
	GridCross
)

// gridStep 是格子线之间的世界空间间距，图案随相机平移缩放而非粘屏幕。
const gridStep = 40.0

// paintGrid 用所选格子填充可见区域。单元格短于约几个设备像素时退出，
// 以便缩得很远时图案自行淡出而非糊成一片。
func (v view) paintGrid(p *ui.Painter) {
	if v.grid == GridNone || v.size(gridStep) < 7 {
		return
	}
	tl := v.cam.ToWorld(Pt{})
	br := v.cam.ToWorld(Pt{X: float64(v.r.W), Y: float64(v.r.H)})
	ink := v.t.Border.Alpha(0.45)
	x0 := math.Floor(tl.X/gridStep) * gridStep
	y0 := math.Floor(tl.Y/gridStep) * gridStep
	if v.grid == GridLines {
		v.gridLines(p, x0, y0, br, ink)
		return
	}
	for x := x0; x <= br.X; x += gridStep {
		for y := y0; y <= br.Y; y += gridStep {
			v.gridMark(p, Pt{X: x, Y: y}, ink)
		}
	}
}

// gridLines 沿每条可见行列画一根线。
func (v view) gridLines(p *ui.Painter, x0, y0 float64, br Pt, ink s.Color) {
	for x := x0; x <= br.X; x += gridStep {
		sx, _ := v.screen(Pt{X: x, Y: 0})
		p.Fill(ui.Rect{X: sx, Y: v.r.Y, W: 1, H: v.r.H}, ink, 0)
	}
	for y := y0; y <= br.Y; y += gridStep {
		_, sy := v.screen(Pt{X: 0, Y: y})
		p.Fill(ui.Rect{X: v.r.X, Y: sy, W: v.r.W, H: 1}, ink, 0)
	}
}

// gridMark 在一个格点交叉处画圆点或十字刻度。
func (v view) gridMark(p *ui.Painter, w Pt, ink s.Color) {
	sx, sy := v.screen(w)
	switch v.grid {
	case GridDots:
		r := v.size(1.6)
		p.Fill(ui.Rect{X: sx - r, Y: sy - r, W: 2 * r, H: 2 * r}, ink, r)
	case GridCross:
		l := v.size(4)
		p.Fill(ui.Rect{X: sx - l, Y: sy, W: 2 * l, H: 1}, ink, 0)
		p.Fill(ui.Rect{X: sx, Y: sy - l, W: 1, H: 2 * l}, ink, 0)
	}
}
