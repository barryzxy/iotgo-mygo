package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 两问一条曲线：宽度那件由电流解出截面积，这一件拿线宽乘回铜厚问电流。系数或指数在
// 两处各抄一份，早晚会出现「按 1 A 画的线反读只有 0.9 A」这种对不上的板子。
func TestTraceAmpsRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		amps, rise float64
		layer, oz  int
	}{
		{1, 10, 0, 1}, {2.5, 20, 1, 2}, {0.3, 50, 0, 3}, {3.3, 100, 0, 0},
	} {
		width := trWidthMil(ipcArea(tc.amps, tc.rise, tc.layer), trOzOf(tc.oz))
		got := ipcAmps(width*trOzOf(tc.oz), tc.rise, tc.layer)
		if math.Abs(got-tc.amps) > 1e-9*tc.amps {
			t.Errorf("%v A through %v mil of %d oz came back as %v", tc.amps, width, tc.oz, got)
		}
	}
}

// 面板要钉的是：三排钮里任何一排都得动那一句安培数，而线宽那一格一个字都不许被改写
// ——框里写着制板厂那句「最小 0.2 mm」，把它换成密耳等于把上下文丢掉。
func TestTraceAmpsTool(t *testing.T) {
	width := 15.0
	rise, copper, layer := 10, 1, 0
	tt := ui.NewTester(func() {
		TraceAmpsTool("amps", &width, &rise, &copper, &layer, TraceAmpsToolOptions{})
	}, 560, 680)
	tt.Advance(300 * time.Millisecond)

	// 15 mil、1 oz、允许热 10 度、外层：IPC 表上那一行是「大约 1.2 安」。
	click(t, tt, "Width (mil) Copy")
	if got := tt.Clipboard(); got != "15 mil" {
		t.Errorf("width = %q, want the plain fifteen mils", got)
	}
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "20.55 mil²" {
		t.Errorf("area = %q, want width times the ounce", got)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "1.18 A" {
		t.Errorf("amps = %q, want the curve's answer", got)
	}

	// 埋进介质：铜散不出热，同一截面只剩一半的带载能力，落进毫安那一挡。
	click(t, tt, "Internal")
	if layer != 1 {
		t.Errorf("host layer = %d, want it written back", layer)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "591.56 mA" {
		t.Errorf("internal amps = %q, want about half of the external figure", got)
	}
	// 截面是线宽乘铜厚，跟层号无关：那一行必须原地不动。
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "20.55 mil²" {
		t.Errorf("area = %q after switching layer, want it left alone", got)
	}

	// 换 2 oz（仍在内层）：截面正好翻倍，电流只涨到一点六五倍——那个 0.725 次方说的
	// 就是「厚铜省得没有想象中多」，抄成线性会变成翻倍。
	click(t, tt, "2")
	if copper != 2 {
		t.Errorf("host copper = %d, want the 2 oz index", copper)
	}
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "41.1 mil²" {
		t.Errorf("area = %q, want twice the one ounce section", got)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "977.79 mA" {
		t.Errorf("amps = %q, want the sub-linear step up", got)
	}

	// 温升放到 50 度：截面照旧，能带的电流往上走——这是「允许它热一点」那一挡。
	click(t, tt, "50")
	if rise != 50 {
		t.Errorf("host rise = %d, want it written back", rise)
	}
	click(t, tt, "Trace area Copy")
	if got := tt.Clipboard(); got != "41.1 mil²" {
		t.Errorf("area = %q after switching rise, want it left alone", got)
	}
	click(t, tt, "Current capacity Copy")
	if got := tt.Clipboard(); got != "1.99 A" {
		t.Errorf("amps = %q, want it up with the allowed rise", got)
	}

	// 那一格吃「数字加单位」：制板厂回话用的是毫米，让人先换算再打进来等于没省。
	click(t, tt, "Trace width (mil or mm)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0.38mm")
	tt.Frame()
	if math.Abs(width-0.38/0.0254) > 1e-6 {
		t.Errorf("host width = %v, want the millimetres folded to mils", width)
	}
	click(t, tt, "Width (mm) Copy")
	if got := tt.Clipboard(); got != "0.38 mm" {
		t.Errorf("width = %q, want the figure from the fab email back", got)
	}
	// 宿主被换成密耳了，但框里那串字不能跟着变成换算出来的长小数。
	missing(t, tt, "14.960629921259843")

	// 敲一串读不出的字：报那一句，四行一起撤，也不许把宿主那个既成事实的线宽改掉。
	click(t, tt, "Trace width (mil or mm)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0.38xm")
	tt.Frame()
	find(t, tt, "not a length (15mil, 0.38mm, 2oz)")
	missing(t, tt, "Current capacity Copy")
	if math.Abs(width-0.38/0.0254) > 1e-6 {
		t.Errorf("host width = %v after a bad draft, want it left alone", width)
	}

	// 认不得的温升在装配那一轮就退了保守那一挡：钮必须有一颗亮着。
	odd := 15
	tt2 := ui.NewTester(func() {
		TraceAmpsTool("amps", &width, &odd, &copper, &layer, TraceAmpsToolOptions{})
	}, 560, 680)
	tt2.Advance(300 * time.Millisecond)
	if odd != 10 {
		t.Errorf("host rise = %d, want it snapped to the conservative row", odd)
	}

	panics(t, "TraceAmpsTool without a label", func() {
		render(func() { TraceAmpsTool("", &width, &rise, &copper, &layer, TraceAmpsToolOptions{}) })
	})
	panics(t, "TraceAmpsTool without a bound pointer", func() {
		render(func() { TraceAmpsTool("amps", &width, &rise, nil, &layer, TraceAmpsToolOptions{}) })
	})
}
