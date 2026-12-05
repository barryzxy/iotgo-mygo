package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// controlFrame 跑一帧把 Context 交给断言；控件度量只在有主题时才算得出来。
func controlFrame(t *testing.T, fn func(c *ui.Context)) {
	t.Helper()
	ui.NewTesterWith(func(c *ui.Context) {
		fn(c)
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
}

// 控件度量都是 Space 的倍数：按钮、输入框、下拉共用这几个数，同行才会等高。
// 直接对拍 Space(档位)，防止哪天有人把它写成写死的 DIP 把行高重新拉开。
func TestControlMetricsAreSpaceMultiples(t *testing.T) {
	defer Use(Default())
	controlFrame(t, func(c *ui.Context) {
		tt := c.Theme()
		if got, want := ControlPadY(c), tt.Space(controlPadYSteps); got != want {
			t.Errorf("ControlPadY = %v，want %v", got, want)
		}
		if got, want := ControlPadX(c), tt.Space(controlPadXSteps); got != want {
			t.Errorf("ControlPadX = %v，want %v", got, want)
		}
		// 最小高度与竖排间距同档：成列堆控件时，缝和块本身一般高才匀。
		if got, want := ControlGap(c), ControlMinHeight(c); got != want {
			t.Errorf("ControlGap = %v，want 与 ControlMinHeight 相等 %v", got, want)
		}
	})
}

// 密度加倍时度量同步加倍：宿主换密度档，按钮与输入框一起变高，而不是各留各的。
func TestControlMetricsFollowSpacing(t *testing.T) {
	defer Use(Default())
	controlFrame(t, func(c *ui.Context) {
		wide := *c.Theme()
		wide.Spacing = 8
		c.SetTheme(&wide)
		if got, want := ControlPadY(c), Space(c, controlPadYSteps); got != want {
			t.Errorf("Spacing=8 时 ControlPadY = %v，want %v", got, want)
		}
		if got, want := ControlPadX(c), Space(c, controlPadXSteps); got != want {
			t.Errorf("Spacing=8 时 ControlPadX = %v，want %v", got, want)
		}
		if got, want := ControlPadY(c), float32(12); got != want {
			t.Errorf("Spacing=8 时 ControlPadY 应为 Space(1.5)=%v，got %v", want, got)
		}
	})
}
