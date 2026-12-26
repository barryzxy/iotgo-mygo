package shell

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestFrameThemeRepaintsAssembledMetrics walks the path a density switch takes to
// reach numbers a host worked out while building: theme.Use publishes a table and no
// signal, so nothing moves until the host re-asks its Theme func — and once it does,
// the spacing and insets read during assembly shrink with the new density.
//
// 反方向同样钉住：只 Use 不推信号，壳连主题都不会重问一轮，屏上的数仍停在旧档。
// 谁把「换档会自动通知窗口」当成既成事实写进宿主，这里先红，逼他补上那一推。
func TestFrameThemeRepaintsAssembledMetrics(t *testing.T) {
	defer theme.Use(theme.Default())
	// 宿主把「换过一次档」记成一格代号读进主题函数：theme.For 读语言表时不订阅，
	// 少了这一格，installTheme 的那轮 memo 根本不会重跑。
	relaxed := ui.NewSignal(0)
	built := 0
	var space, pad []float32
	f, _ := fixture(SidebarOptions{
		Theme: func() *ui.Theme {
			relaxed.Get()
			return theme.For(theme.Options{})
		},
		Content: func() {
			built++
			space = append(space, theme.Space(1))
			pad = append(pad, theme.InsetCard.Pad())
		},
	})
	tt := uitest.Open(t, f.view, 820, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if built != 1 {
		t.Fatalf("one frame assembled the page %d times", built)
	}
	if err := theme.Use(theme.Language{Metrics: theme.MetricTokens{Density: theme.DensityCompact}}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if built != 1 {
		t.Fatalf("theme.Use alone re-assembled the page %d times, want it to wait for the host", built)
	}
	relaxed.Set(1)
	tt.Frame()
	if built != 2 {
		t.Fatalf("the host moved its generation but the page was assembled %d times", built)
	}
	factor := theme.DensityCompact.Factor()
	if got := space[1] / space[0]; !nearly(got, factor) {
		t.Errorf("spacing went %v -> %v (ratio %v), want the compact factor %v", space[0], space[1], got, factor)
	}
	if got := pad[1] / pad[0]; !nearly(got, factor) {
		t.Errorf("inset went %v -> %v (ratio %v), want the compact factor %v", pad[0], pad[1], got, factor)
	}
	quiet(t, tt)
}

// nearly 容一次舍入的差：倍数落在 DIP 上不会精确相等，但它也没被抹成整数。
func nearly(got, want float32) bool {
	d := got - want
	return d < 0.001 && d > -0.001
}
