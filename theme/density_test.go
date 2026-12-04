package theme

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 密度档的倍数按紧凑到宽松单调递增，默认档恰好是 1。
func TestDensityFactorOrder(t *testing.T) {
	if DensityDefault.Factor() != 1 {
		t.Errorf("默认密度应为 1，得到 %v", DensityDefault.Factor())
	}
	seq := []float32{DensityCompact.Factor(), DensityDefault.Factor(), DensitySnug.Factor(), DensityRoomy.Factor()}
	for i := 1; i < len(seq); i++ {
		if seq[i-1] >= seq[i] {
			t.Fatalf("密度倍数不单调：%v", seq)
		}
	}
}

// 开启密度后控件高度随之收放，且比例落在该档的倍数上。
func TestDensityScalesHeight(t *testing.T) {
	defer Use(Default())
	tester := func(fn func(c *ui.Context)) {
		ui.NewTesterWith(func(c *ui.Context) { fn(c); ui.Box(c) }, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
	}
	var md, compact float32
	tester(func(c *ui.Context) { md = Height(c, ShapeButton, SizeMD) })
	if err := Use(Language{Metrics: MetricTokens{Density: DensityCompact}}); err != nil {
		t.Fatal(err)
	}
	tester(func(c *ui.Context) { compact = Height(c, ShapeButton, SizeMD) })
	if compact >= md {
		t.Fatalf("紧凑高度 %v 应小于默认 %v", compact, md)
	}
	if math.Abs(float64(compact/md)-0.85) > 0.01 {
		t.Errorf("紧凑比例应约 0.85，得到 %v", compact/md)
	}
}

// For 从绝对参考重算 Spacing：把结果装回去再算一次不变，宿主每帧 Apply 也不会累加。
func TestDensitySpacingIdempotent(t *testing.T) {
	defer Use(Default())
	if err := Use(Language{Metrics: MetricTokens{Density: DensityCompact}}); err != nil {
		t.Fatal(err)
	}
	ui.NewTesterWith(func(c *ui.Context) {
		base := *c.Theme()
		base.Spacing = 123
		c.SetTheme(&base)
		once := For(c, Options{})
		if once.Spacing == 123 || once.Spacing <= 0 {
			t.Errorf("启用密度后 Spacing 应从脏值 123 被重算，得到 %v", once.Spacing)
		}
		c.SetTheme(once)
		if again := For(c, Options{}); again.Spacing != once.Spacing {
			t.Errorf("二次 For 让 Spacing 累加了：%v vs %v", again.Spacing, once.Spacing)
		}
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
}

// 默认密度不改写 Spacing，保持系统值。
func TestDensityDefaultLeavesSpacing(t *testing.T) {
	defer Use(Default())
	ui.NewTesterWith(func(c *ui.Context) {
		before := c.Theme().Spacing
		got := For(c, Options{})
		if got.Spacing != before {
			t.Errorf("默认密度动了 Spacing：%v -> %v", before, got.Spacing)
		}
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
}
