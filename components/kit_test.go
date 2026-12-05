package components

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/egoist/mygo/ui"
)

// click 按下可访问名为 s 的元素并补一帧。
func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatalf("click %q: %v", s, err)
	}
	tt.Frame()
}

// 高危按钮第一次点击只武装自己，第二次才放行。
func TestHoldDangerTwoPresses(t *testing.T) {
	var armed time.Time
	acted := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if HoldDanger(c, "del", "Write", "Press again", &armed, false, false, "") {
			acted++
		}
	}, 260, 120)
	click(t, tt, "Write")
	if armed.IsZero() || acted != 0 {
		t.Fatalf("armed %v with %d acts", armed.IsZero(), acted)
	}
	click(t, tt, "Press again")
	if acted != 1 || !armed.IsZero() {
		t.Errorf("confirm gave %d acts, armed %v", acted, armed)
	}
	// 过期后必须回到静止文字，否则一次被放弃的点击会永远等确认。
	armed = time.Now()
	tt.Advance(holdWindow + time.Second)
	tt.Frame()
	click(t, tt, "Write")
	if acted != 1 || armed.IsZero() {
		t.Errorf("the press after the window acted %d times, armed %v", acted, armed.IsZero())
	}
}

// 门面把选择汇报回布尔，值也落在调用方绑定的指针上。
func TestChooseReportsChange(t *testing.T) {
	picked, sel := "", "one"
	tt := ui.NewTester(func(c *ui.Context) {
		words := []string{"one", "two", "three"}
		if Choose(c, "port", "port", &sel, words, nil) {
			picked = sel
		}
	}, 260, 260)
	click(t, tt, "port")
	click(t, tt, "two")
	if picked != "two" {
		t.Errorf("choose gave %q, want two", picked)
	}
}

// 页签门面把回调事件收进结果结构。
func TestTabsResult(t *testing.T) {
	selected, changed, closed, added := 0, false, -1, false
	tt := ui.NewTester(func(c *ui.Context) {
		res := Tabs(c, &selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabsOptions{
			TabBarOptions: navigation.TabBarOptions{Closable: true, Addable: true},
		})
		changed = changed || res.Changed
		added = added || res.Added
		if res.Closed >= 0 {
			closed = res.Closed
		}
	}, 460, 120)
	click(t, tt, "Two")
	if !changed || selected != 1 {
		t.Errorf("changed %v with selection %d", changed, selected)
	}
	click(t, tt, "Close One")
	if closed != 0 {
		t.Errorf("closed %d, want 0", closed)
	}
	click(t, tt, "Add tab")
	if !added {
		t.Error("the add button was not reported")
	}
}

// 单独的 rail 行仍可点，选中态不吞掉点击。
func TestRailItemClicks(t *testing.T) {
	hit := false
	tt := ui.NewTester(func(c *ui.Context) {
		b := RailItem(c, "rail-1", "Trend", "trending-up", hit)
		if b.Clicked() {
			hit = true
		}
	}, 120, 80)
	click(t, tt, "Trend")
	if !hit {
		t.Error("the rail row swallowed the press")
	}
}
