package components

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/sound"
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

// 高危按钮第一次点击只武装自己，第二次才放行。
func TestHoldDangerTwoPresses(t *testing.T) {
	var armed time.Time
	acted := 0
	tt := ui.NewTester(func() {
		if HoldDanger("del", "Write", "Press again", &armed, false, false, "") {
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
	tt := ui.NewTester(func() {
		words := []string{"one", "two", "three"}
		if Choose("port", "port", &sel, words, nil) {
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
	tt := ui.NewTester(func() {
		res := Tabs(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabsOptions{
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
	tt := ui.NewTester(func() {
		b := RailItem("rail-1", "Trend", "trending-up", hit)
		// TODO(mygo 1.0): this handler changes hit, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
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
	tt := ui.NewTester(func() {
		for _, b := range []ui.Element{
			NavItem("nav-1", "Trend", "trending-up", hit, 0),
			NavChildRow("child-1", "10.0.0.7", "", hit),
			RailItem("rail-1", "Alarms", "bell", false),
		} {
			if b.Clicked() {
				hit = true
			}
		}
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
