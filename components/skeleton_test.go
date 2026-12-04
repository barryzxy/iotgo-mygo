package components

// skeleton_test.go 只验两件真会坏的：渐变停靠点乱序或越界会把整块占位画成
// 亮色，「减少动效」下还在要帧会让一个空窗口一直重绘。哪一行占几成宽、圆角
// 几像素、带子扫到第几帧，都是给人看的，不进断言。

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// sameColor 只比 sRGB 四个分量：Color 里还藏着宽色域的另一种表示，整体比结构体
// 会因为「同一个颜色的另一种记法」而红。
func sameColor(a, b ui.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
}

// 扫光带从块外扫到块外，一路上停靠点必须递增、落在 0~1 之内、首尾各占一格；
// 带子还没进画面或已经离开时，一个亮点也不该留下（否则边缘凭空亮一块）。
func TestShimmerStopsStayOrdered(t *testing.T) {
	base, peak := ui.RGB(200, 200, 200), ui.RGB(255, 255, 255)
	const band = float32(.2)
	// 用整数下标算中心，避免累加的浮点误差让循环里的边界判断和实现里不一致。
	for i := -20; i <= 40; i++ {
		center := float32(i) / 20
		stops := shimmerStops(base, peak, center, band)
		if len(stops) < 2 {
			t.Fatalf("中心 %v 时只剩 %d 个停靠点", center, len(stops))
		}
		if stops[0].At != 0 || stops[len(stops)-1].At != 1 {
			t.Fatalf("中心 %v 时首尾不是 0 和 1: %v", center, stops)
		}
		lit := 0
		for n, s := range stops {
			if s.At < 0 || s.At > 1 {
				t.Fatalf("中心 %v 时第 %d 个停靠点越界: %v", center, n, s.At)
			}
			if n > 0 && s.At < stops[n-1].At {
				t.Fatalf("中心 %v 时停靠点乱序: %v", center, stops)
			}
			if sameColor(s.Color, peak) {
				lit++
			}
		}
		want := 0
		if center+band > 0 && center-band < 1 {
			want = 1
		}
		if lit != want {
			t.Fatalf("中心 %v 时亮点 %d 个，应为 %d: %v", center, lit, want, stops)
		}
	}
}

// 桌面要求减少动效时占位静止：静止的占位不每帧一画，所以也不该问帧——
// 否则一个空窗口会一直重绘下去。
func TestSkeletonGoesStillWithReduceMotion(t *testing.T) {
	tt := ui.NewTesterWith(column(func(c *ui.Context) {
		SkeletonText(c, SkeletonTextProps{Lines: 3})
	}), 480, 360, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("默认该有扫光：一帧就停的占位不会动")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("要求减少动效后仍在要帧，占位还在扫")
	}
}

// 整块占位只说一句话：小条各自报名，读屏念出来是「正在加载正在加载正在加载」。
func TestSkeletonRowsAnnounceOnce(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		SkeletonRows(c, SkeletonRowsProps{Rows: 3, Lines: 2, Avatar: true, Label: "正在加载设备"})
	}))
	var named []string
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleStatus {
			named = append(named, info.Name)
		}
	}
	if len(named) != 1 || named[0] != "正在加载设备" {
		t.Fatalf("占位行报了 %v，应只有整块那一句", named)
	}
}
