package smithchart

import (
	"testing"
)

// TestSweepChevronStandsOnTheLastReading 闭合 chevron 曾标在末读数后一项，
// 导致索引用 Chart 请求方向箭时越界而非标记 sweep 终点。
func TestSweepChevronStandsOnTheLastReading(t *testing.T) {
	// 三次读数，末为 1+j2；320 盒内圆盘将其画在 240,80。
	// stride 为整段 sweep，故唯一可请求箭为闭合 chevron。
	sweep := []Z{{R: 1, X: 0}, {R: 2, X: 1}, {R: 1, X: 2}}
	// 线宽与箭同宽，计数时得到三角而非混合色。
	inks := func(arrows bool) int {
		pal := flatPalette()
		pal.TraceWidth = 6
		tt, _, _ := chartTester(t, 320, 320, Props{
			Palette: &pal,
			Traces:  []Trace{{Points: sweep, Arrows: arrows, ArrowEvery: len(sweep)}},
		})
		return painted(tt.Image(), 224, 70, 30, 30, pal.Trace)
	}
	// 线两端都进框，比的是标记差异而非三角像素数。
	if plain, marked := inks(false), inks(true); marked <= plain+40 {
		t.Errorf("a sweep asked for a closing chevron painted %d of its colour where the line alone paints %d", marked, plain)
	}
}
