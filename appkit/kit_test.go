package appkit

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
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

// baseline 把 Recent 填成本包不会发的 Swipe，好让 cues 只看之后的。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Swipe {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

// quiet checks what 1.0 makes a view pay for: reads that never update and
// effects that never run again.
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
}

// 高危按钮第一次点击只武装自己，第二次才放行。
func TestHoldDangerTwoPresses(t *testing.T) {
	var armed time.Time
	acted := 0
	tt := uitest.Open(t, func() {
		HoldDanger("del", "Write", "Press again", &armed, false, false, "", func() { acted++ })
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
	tt := uitest.Open(t, func() {
		words := []string{"one", "two", "three"}
		Choose("port", "port", &sel, words, nil, func(v string) { picked = v }, ChooseOptions{})
	}, 260, 260)
	click(t, tt, "port")
	click(t, tt, "two")
	if picked != "two" {
		t.Errorf("choose gave %q, want two", picked)
	}
}

// 门面把 key 一并交给库当身份，宿主整页重装配时刚点开的下拉才不会跟着旧树散架。
// 回归的是串口那台机器：连着端口时每半秒推一格 rev 重来一遍工具条，操作员看到的是
// 「点开一闪就关」。
func TestChoosePopupStaysOpenOnRebuild(t *testing.T) {
	sel := "one"
	rev := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			ui.DynamicOn(rev.Get, func(int) {
				ChooseFixed("port", "port", 120, &sel, []string{"one", "two", "three"}, nil, func(string) {}, ChooseOptions{})
			})
		})
	}, 260, 260)
	tt.Frame()
	click(t, tt, "port")
	if !tt.HasText("three") {
		t.Fatalf("the popup never opened: %q", tt.Texts())
	}
	rev.Set(1)
	tt.Frame()
	if !tt.HasText("three") {
		t.Errorf("the rebuild closed the popup: %q", tt.Texts())
	}
	quiet(t, tt)
}

// 页签门面把回调事件直通宿主：1.0 里返回的结构体在回调发生前就交出去了。
func TestTabsResult(t *testing.T) {
	selected, changed, closed, added := 0, false, -1, false
	tt := uitest.Open(t, func() {
		Tabs(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabsOptions{
			TabBarOptions: navigation.TabBarOptions{
				Closable: true, Addable: true,
				Changed: func(int) { changed = true },
				Closed:  func(i int) { closed = i },
				Added:   func() { added = true },
			},
		})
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
	tt := uitest.Open(t, func() {
		RailItem("rail-1", "Trend", "trending-up", false).OnClick(func() {
			hit = true
		})
	}, 120, 80)
	click(t, tt, "Trend")
	if !hit {
		t.Error("the rail row swallowed the press")
	}
}

// 侧栏三种行自己发声，宿主的 Clicked() 只管路由：迁移时丢了这一声，
// 点行就只剩下颜色在动。
func TestSidebarRowsMakeTheirCue(t *testing.T) {
	hit := false
	tt := uitest.Open(t, func() {
		// 三行各自挂上宿主的路由回调：库只负责发声，点击归调用方。
		NavItem("nav-1", "Trend", "trending-up", false, 0).OnClick(func() { hit = true })
		NavChildRow("child-1", "10.0.0.7", "", false).OnClick(func() { hit = true })
		RailItem("rail-1", "Alarms", "bell", false).OnClick(func() { hit = true })
	}, 260, 200)
	before := baseline()
	click(t, tt, "Trend")
	cues(t, before, sound.Select)
	click(t, tt, "10.0.0.7")
	cues(t, before, sound.Select, sound.Select)
	click(t, tt, "Alarms")
	cues(t, before, sound.Select, sound.Select, sound.Select)
	if !hit {
		t.Error("the rows did not report their clicks")
	}
}

// 回归：rail 行的字色与底色目标是装配轮算好的普通值，写成 AnimateColorTo
// 会造一个读不到任何信号的 Watch，dev 日志里每次装配都报「first run read no
// signal: it depends on nothing」。颜色已定，不该留一个永不重跑的效果。
func TestSidebarRowsMakeNoWatchThatNeverRuns(t *testing.T) {
	tt := uitest.Open(t, func() {
		RailItem("rail-1", "Alarms", "bell", true)
		RailItemTip("rail-2", "Link", "Link up", "wifi", false)
		NavItem("nav-1", "Trend", "trending-up", true, 0)
		NavChildRow("child-1", "10.0.0.7", "Modbus", false)
	}, 260, 240)
	quiet(t, tt)
}

// 回归：Selected() 默认铺满 Accent；rail 图标也是 Accent，若不用 Checked 盖掉
// 默认底，选中后整块实心蓝、图标隐身——看起来像「点了没刷新」。
func TestRailItemSelectedKeepsTheIconVisible(t *testing.T) {
	tt := uitest.Open(t, func() {
		RailItem("rail-on", "Decoder", "calculator", true)
		RailItem("rail-off", "Exchange", "arrow-left-right", false)
	}, 80, 80)
	tt.Frame()
	if !tt.Checked("Decoder") {
		t.Fatal("the selected rail row is not marked checked")
	}
	if tt.Checked("Exchange") {
		t.Fatal("the idle rail row was marked checked")
	}
	quiet(t, tt)
}
