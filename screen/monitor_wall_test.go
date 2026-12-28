package screen

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// wallPanels 拼 n 格，每格跨整排：于是一排就是一格，n 格就是 n 排，
// 「视口外那几排不建元素」这件事才在测试里数得出来。
func wallPanels(n int) []WallPanel {
	out := make([]WallPanel, n)
	for i := range out {
		title, note := fmt.Sprintf("Panel %d", i+1), fmt.Sprint(i*7)
		out[i] = WallPanel{Title: title, Draw: func() { ui.Text(note) }}
	}
	return out
}

// 定高虚拟化是真的少建元素：视口只有两排高，最后一格就不该在屏上。
func TestMonitorWallBuildsOnlyVisibleRows(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		MonitorWall(MonitorWallOptions{Panels: wallPanels(24), Body: 170, Cell: 30})
	}), 900, 400)
	if !tt.HasExactText("Panel 1") {
		t.Errorf("头一排没上屏：%q", tt.Texts())
	}
	if tt.HasExactText("Panel 24") {
		t.Errorf("视口外那一排也建了元素：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "MonitorWall bands")
}

// 跨列的那一格把同排挤满：两格一排时第三格才落到下一排，所以断的是屏上的先后。
func TestMonitorWallBandsByColumns(t *testing.T) {
	one := func(title string) WallPanel {
		return WallPanel{Title: title, Draw: func() { ui.Text(title + " body") }}
	}
	panels := []WallPanel{{Title: "Wide", Cols: 2, Draw: func() { ui.Text("wide body") }}, one("Narrow"), one("Last")}
	tt := uitest.Open(t, uitest.Padded(func() {
		MonitorWall(MonitorWallOptions{Columns: 2, Panels: panels, Body: 320, Cell: 30})
	}), 900, 400)
	if !tt.HasExactText("Wide") || !tt.HasExactText("Narrow") || !tt.HasExactText("Last") {
		t.Errorf("三格没都上屏：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "MonitorWall columns")
}

// 顶栏那颗计数读的是宿主指针：宿主写了新数，下一帧屏上跟着换，页里不留副本。
func TestMonitorWallLiveCount(t *testing.T) {
	live := 120
	tt := uitest.Open(t, uitest.Padded(func() {
		MonitorWall(MonitorWallOptions{Live: &live, Panels: wallPanels(1)})
	}), 900, 400)
	if !tt.HasExactText("120") {
		t.Errorf("开局那个数没上屏：%q", tt.Texts())
	}
	live = 340
	tt.Advance(50 * time.Millisecond)
	if !tt.HasExactText("340") {
		t.Errorf("宿主写了新数而屏上没跟到：%q", tt.Texts())
	}
	// 这里不调 Rests：dashboard.Realtime 那颗圆点本来就是始终脉动的，
	// 「静下来」对那不是个建立得住的条件。
}

// 一格都没有时要有话说，而不是顶栏下面一片空。
func TestMonitorWallEmpty(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		MonitorWall(MonitorWallOptions{})
	}), 900, 400)
	if !tt.HasExactText("No panels on this wall") {
		t.Errorf("空格子没给话术：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "MonitorWall empty")
}

// 有标题没手，画出来就是一片空白：宁可当场说清是哪一格。
func TestMonitorWallNeedsDrawer(t *testing.T) {
	uitest.Panics(t, "screen: MonitorWall panel 0 needs a title and a drawer", func() {
		ui.Render(func() {
			MonitorWall(MonitorWallOptions{Panels: []WallPanel{{Title: "Alone"}}})
		}, 900, 400, 1)
	})
}
