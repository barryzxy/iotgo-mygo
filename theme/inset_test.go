package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// insetFrame 跑一帧把 Context 交给断言；内边距档位只在有主题时才算得出来。
func insetFrame(t *testing.T, fn func(c *ui.Context)) {
	t.Helper()
	ui.NewTesterWith(func(c *ui.Context) {
		fn(c)
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
}

// 档位必须逐级变宽：挑了更宽的档却拿到更挤的留白，说明表被写坏了。
// 一档只有一个数，四边同值，所以不再有「横向 vs 纵向」可比。
func TestInsetsRiseWithTier(t *testing.T) {
	for i := Inset(1); i < Inset(len(insets)); i++ {
		if insets[i] <= insets[i-1] {
			t.Errorf("档位 %d 没有比 %d 更宽：%v vs %v", i, i-1, insets[i-1], insets[i])
		}
	}
}

// 档位取的是 Space 的半整数倍，因此默认密度下一律落在 2 DIP 的半格上，
// 不会冒出 13.7 这种和边框、字号都对不齐的数。
func TestInsetsSitOnTheGrid(t *testing.T) {
	for i, n := range insets {
		if half := n * 2; half != float32(int(half)) {
			t.Errorf("档位 %d 用了非半格倍数 %v", i, n)
		}
	}
}

// Pad 必须跟着主题的 Spacing 走：宿主换密度档（由 For 折算进 Spacing）
// 或直接放大间距基准，容器要跟着收放，而不是停在写死的 DIP 上。
func TestInsetsFollowSpacing(t *testing.T) {
	defer Use(Default())
	insetFrame(t, func(c *ui.Context) {
		tt := c.Theme()
		if got := InsetCard.Pad(c); got != tt.Space(3.5) {
			t.Errorf("InsetCard.Pad = %v，want %v", got, tt.Space(3.5))
		}
	})

	// 密度加倍时档位同步加倍，证明它是 Space 的倍数而不是常量。
	insetFrame(t, func(c *ui.Context) {
		wide := *c.Theme()
		wide.Spacing = 8
		c.SetTheme(&wide)
		if got := InsetCard.Pad(c); got != 28 {
			t.Errorf("Spacing=8 时 InsetCard.Pad = %v，want 28", got)
		}
		if got := InsetBadge.Pad(c); got != 8 {
			t.Errorf("Spacing=8 时 InsetBadge.Pad = %v，want 8", got)
		}
	})
}

// 越界的档位收到最宽一档：绘制路径上的 panic 会让整扇窗口黑掉。
func TestInsetClampsUnknownTier(t *testing.T) {
	defer Use(Default())
	insetFrame(t, func(c *ui.Context) {
		odd := Inset(len(insets) + 3)
		if got, want := odd.Pad(c), InsetSection.Pad(c); got != want {
			t.Errorf("未知档位 = %v，want %v", got, want)
		}
	})
}
