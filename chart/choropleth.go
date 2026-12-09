package chart

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// GeoPoint 是经纬度（度）。|纬|>85.05 绘制时钳位：
// Web Mercator 会到无穷，两极无意义着色带。
type GeoPoint struct{ Lon, Lat float64 }

// Polygon 是外环加点可选孔洞。环不得跨反子午线。
// 填充用 even-odd 规则，孔洞像 SVG 一样镂空。
type Polygon struct{ Rings [][]GeoPoint }

// GeoRegion 是地图区域，Value 决定深浅。ID 稳定（国家/区划码）；
// Label 供 tooltip；Polygons 可有多块不相连部分。
type GeoRegion struct {
	ID, Label string
	Value     float64
	Polygons  []Polygon
}

// ChoroplethOptions 用于配置 Choropleth。
type ChoroplethOptions struct {
	// Height 为地图高度；零则用默认。
	Height float32
	// Format 打印区域值；空则用 "%g"。
	Format string
}

// maxMercatorLat 是 Web Mercator 纬度截止，投影保持有限。
const maxMercatorLat = 85.0511287798

// mercator 把纬度投影为 Web Mercator 的 y（球面弧度）。
func mercatorY(lat float64) float64 {
	if lat > maxMercatorLat {
		lat = maxMercatorLat
	} else if lat < -maxMercatorLat {
		lat = -maxMercatorLat
	}
	phi := lat * math.Pi / 180
	return math.Log(math.Tan(math.Pi/4 + phi/2))
}

// Choropleth 按值由低到高填充区域，Web Mercator 拟合多边形。
// at 为选中区域，-1 为无；悬停提示 Label 与值；点击选中。
func Choropleth(label string, regions []GeoRegion, at *int, o ChoroplethOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(regions) == 0 {
		panic("chart: Choropleth needs a label and regions")
	}
	def(&o.Format, "%g")
	chosen("Choropleth", label, at, len(regions))
	picked := sel(at)

	ids := make([]string, len(regions))
	vals := make([]float64, len(regions))
	// 各环投影一次取边界，使整图装入盒子。
	type pRing struct {
		region, poly, ring int
		pts                []ui.Point
	}
	var all []pRing
	var lonLo, lonHi, yLo, yHi = math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for ri, rg := range regions {
		if rg.ID == "" || rg.Label == "" {
			panic(fmt.Sprintf("chart: Choropleth %q regions need an id and a label", label))
		}
		if len(rg.Polygons) == 0 {
			panic(fmt.Sprintf("chart: Choropleth %q region %q needs polygons", label, rg.ID))
		}
		finite("Choropleth", label, rg.Value)
		ids[ri], vals[ri] = rg.ID, rg.Value
		for pi, pg := range rg.Polygons {
			for qi, ring := range pg.Rings {
				if len(ring) < 3 {
					panic(fmt.Sprintf("chart: Choropleth %q region %q rings need three points", label, rg.ID))
				}
				pts := make([]ui.Point, len(ring))
				for k, pt := range ring {
					x := pt.Lon * math.Pi / 180
					y := mercatorY(pt.Lat)
					pts[k] = ui.Point{X: float32(x), Y: float32(y)}
					lonLo, lonHi = min(lonLo, x), max(lonHi, x)
					yLo, yHi = min(yLo, y), max(yHi, y)
				}
				all = append(all, pRing{ri, pi, qi, pts})
			}
		}
	}
	named("Choropleth", label, ids)
	if math.IsInf(lonLo, 0) { // only possible when every ring was rejected above
		panic(fmt.Sprintf("chart: Choropleth %q has no plottable points", label))
	}
	lo, hi := mc.Extent(vals...)
	if hi == lo {
		hi = lo + 1
	}
	// 按区域重组环，供填充与命中测试。
	regs := make([][][][]ui.Point, len(regions)) // region → polygon → ring
	for _, pr := range all {
		for len(regs[pr.region]) <= pr.poly {
			regs[pr.region] = append(regs[pr.region], nil)
		}
		for len(regs[pr.region][pr.poly]) <= pr.ring {
			regs[pr.region][pr.poly] = append(regs[pr.region][pr.poly], nil)
		}
		regs[pr.region][pr.poly][pr.ring] = pr.pts
	}

	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	spanX := max(lonHi-lonLo, 1e-9)
	spanY := max(yHi-yLo, 1e-9)
	root.Children(func() {
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			// 区域靠绘制，生长跟 Painter 时钟。
			ramp := rampOf()
			// 均匀缩放居中留边，保持纵横比。
			// hot 为悬停区域，指针在下方更新；绘制与选中同读，皆触发重绘。
			hot := ui.NewSignal(-1)
			area.Draw(kit.Inside(t.Space(1), func(p *ui.Painter, r ui.Rect) {
				at := picked.Get()
				scale := min(float64(r.W)/spanX, float64(r.H)/spanY)
				offX := r.X + float32((float64(r.W)-spanX*scale)/2)
				offY := r.Y + float32((float64(r.H)-spanY*scale)/2)
				toScreen := func(pt ui.Point) (float32, float32) {
					return offX + (pt.X-float32(lonLo))*float32(scale),
						offY - (pt.Y-float32(yLo))*float32(scale) // mercator y grows up
				}
				// 按值序绘制，避免小高值区被大低值邻居盖住。
				order := make([]int, len(regs))
				for i := range order {
					order[i] = i
				}
				sortByVal(order, vals)
				for _, ri := range order {
					k := (vals[ri] - lo) / (hi - lo)
					ink := t.Accent.Mix(t.Surface, float32(0.85*(1-k)))
					alpha := float32(0.35 + 0.65*k)
					if at >= 0 && at != ri {
						alpha *= 0.45
					}
					var path ui.Path
					for _, poly := range regs[ri] {
						for _, ring := range poly {
							sx, sy := toScreen(ring[0])
							path.MoveTo(sx, sy)
							for _, pt := range ring[1:] {
								sx, sy := toScreen(pt)
								path.LineTo(sx, sy)
							}
							path.Close()
						}
					}
					path.FillRule(ui.EvenOdd)
					p.FillPath(&path, ink.Alpha(alpha*ramp(p)))
					// 细线分界，选中区域最亮。
					stroke := s.Palette.Background.Alpha(0.5 * ramp(p))
					if at == ri || hot.Peek() == ri {
						stroke = s.Palette.Text.Alpha(0.8 * ramp(p))
					}
					p.StrokePath(&path, 1, stroke)
				}
			}))
			// 在 mercator 空间命中测试，与上缩放独立：
			// 指针改 hot，点击选中，tooltip 绑定悬停区。
			hit := func(x, y float32) int {
				return hitRegion(regs, x, y, lonLo, yLo, spanX, spanY, area)
			}
			area.OnPointerMove(func(x, y float32) {
				if ri := hit(x, y); ri != hot.Peek() {
					hot.Set(ri)
				}
			})
			area.OnHover(func(in bool) {
				if !in {
					hot.Set(-1)
				}
			})
			area.OnClick(func() {
				if ri := hot.Peek(); ri >= 0 {
					choose(root, picked, ri, "Choropleth")
				}
			})
			area.Tooltip(func() string {
				if ri := hot.Get(); ri >= 0 {
					return fmt.Sprintf("%s: ", regions[ri].Label) + fmt.Sprintf(o.Format, regions[ri].Value)
				}
				return label
			})
			// 绘制期读不唤醒 signal；effect 把悬停带进地图重绘。
			ui.Effect(func() { hot.Get(); area.Repaint() })
		})
		legendScale(lo, hi, o.Format)
	})
	return root
}

// sortByVal 按值升序排下标（插入排序保稳定）。
func sortByVal(order []int, vals []float64) {
	for i := 1; i < len(order); i++ {
		for j := i; j > 0 && vals[order[j]] < vals[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
}

// hitRegion 返回指针下区域或 -1。点按绘制同款缩放映回 mercator，
// 用 even-odd 测试，孔洞会拒绝命中。
func hitRegion(regs [][][][]ui.Point, px, py float32, lonLo, yLo float64, spanX, spanY float64, area ui.Element) int {
	r := area.Bounds()
	scale := min(float64(r.W)/spanX, float64(r.H)/spanY)
	offX := r.X + float32((float64(r.W)-spanX*scale)/2)
	offY := r.Y + float32((float64(r.H)-spanY*scale)/2)
	mx := float64((px-offX)/float32(scale)) + lonLo
	my := float64((offY-py)/float32(scale)) + yLo
	// 从大值到小值扫描，与绘制层序一致以命中。
	for ri := len(regs) - 1; ri >= 0; ri-- {
		inside := false
		for _, poly := range regs[ri] {
			for _, ring := range poly {
				if pointInRing(mx, my, ring) {
					inside = !inside
				}
			}
		}
		if inside {
			return ri
		}
	}
	return -1
}

// pointInRing 对闭合 mercator 环做射线穿交测试。
func pointInRing(x, y float64, ring []ui.Point) bool {
	in := false
	for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
		xi, yi := float64(ring[i].X), float64(ring[i].Y)
		xj, yj := float64(ring[j].X), float64(ring[j].Y)
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}

// legendScale 画低值到高值色条，帮助读深浅。
func legendScale(lo, hi float64, format string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(2))).Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: t.Accent.Mix(t.Surface, 0.85), At: 0}, {Color: s.Palette.Accent, At: 1},
			}}, 0)
		})
		kit.Muted(fmt.Sprintf(format, lo)).Style(s.FontSize(t.Rem(0.7)), s.NoWrap(true))
		kit.Muted(fmt.Sprintf(format, hi)).Style(s.FontSize(t.Rem(0.7)), s.NoWrap(true))
	})
}
