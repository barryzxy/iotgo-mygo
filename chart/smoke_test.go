package chart

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestRenderSmoke 用 ui.Tester 逐类渲染每种图表若干帧，验证 Draw 回调、命中测试
// 与选择路径不 panic（纯逻辑测试不覆盖绘制）。
func TestRenderSmoke(t *testing.T) {
	var st = NewState()
	series := []Series{
		{Label: "a", Ys: []float64{1, 5, 3, 8, 6}},
		{Label: "b", Ys: []float64{2, 3, 7, 4, 9}, Kind: KindArea},
	}
	data := []Datum{
		{Label: "x", Value: 10}, {Label: "y", Value: 20}, {Label: "z", Value: 5},
	}
	labels := []string{"s1", "s2", "s3", "s4"}
	radar := []Series{{Label: "r", Ys: []float64{3, 5, 2, 4}}}

	view := func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			mustEl(t, "Line", func() (ui.Element, error) {
				return Line(c, series, Options{State: st, Indicator: true, ShowGrid: true, YNice: 4})
			})
			mustEl(t, "Area", func() (ui.Element, error) { return Area(c, series, Options{}) })
			mustEl(t, "Scatter", func() (ui.Element, error) { return Scatter(c, series, Options{}) })
			mustEl(t, "Composed", func() (ui.Element, error) { return Composed(c, series, Options{State: st, Indicator: true}) })
			mustEl(t, "Bar", func() (ui.Element, error) { return Bar(c, data, Options{State: st, ShowGrid: true}) })
			mustEl(t, "Sparkline", func() (ui.Element, error) { return Sparkline(c, []float64{1, 2, 1, 3}, Options{}) })
			mustEl(t, "LiveLine", func() (ui.Element, error) { return LiveLine(c, Options{State: st}) })
			mustEl(t, "Pie", func() (ui.Element, error) { return Pie(c, data, Options{State: st}) })
			mustEl(t, "Ring", func() (ui.Element, error) { return Ring(c, data, Options{State: st}) })
			mustEl(t, "Gauge", func() (ui.Element, error) { return Gauge(c, 42, 0, 100, Options{}) })
			mustEl(t, "Radar", func() (ui.Element, error) { return Radar(c, labels, radar, Options{State: st}) })
			mustEl(t, "Funnel", func() (ui.Element, error) { return Funnel(c, data, Options{}) })
			// 工具类。
			Legend(c, LegendFor(c, series), st)
			_ = Brush{} // 保证类型可构造
		})
	}

	tt := ui.NewTester(view, 800, 1200)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
}

func mustEl(t *testing.T, name string, fn func() (ui.Element, error)) {
	t.Helper()
	el, err := fn()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if !el.Valid() {
		t.Fatalf("%s: invalid element", name)
	}
}
