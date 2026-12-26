package dashboard

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// buildOf 是最近一个 padded 视图的重画信号：1.0 里视图只画一次、参数是普通值，
// 测试改了参数就推它一格，重画的也只是自己这一个视图。
var buildOf *ui.Signal[int]

func padded(view func()) func() {
	return func() {
		build := ui.NewSignal(0)
		buildOf = build
		ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() {
			ui.DynamicOn(build.Get, func(int) { view() })
		})
	}
}

// rebuilt 把 padded 视图按测试改过的参数再画一次。
func rebuilt(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if buildOf == nil {
		t.Fatal("rebuilt before any padded view")
	}
	buildOf.Set(buildOf.Peek() + 1)
	tt.Frame()
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("animation did not settle")
	}
	// 巡检断言挂在这个每测试都走的入口上，新写的测试不必记得单独调 quiet。
	quiet(t, tt)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if len(got) != len(want) {
		t.Errorf("cues %v, want %v", got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("cues %v, want %v", got, want)
		}
	}
}

// quiet 断言本包的三类巡检报告为空：绘图读数里裸读宿主值（Untracked）、给一个
// 恒定的目标套层补间（StaticEffects，建好即终值，每帧白造一个 Animated）、以及往
// 别的信号名下写（OwnedWrites）。三者都会让画面停在首轮算出的值。
// 站点只按路径筛本库的 dashboard/，因为 Tester 报的是编译期的绝对路径。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	// 带上类别再报，因为三类的修法不同：裸读要接信号，恒目标要去掉包装。
	for _, k := range []struct {
		what string
		got  []string
	}{
		{"裸读宿主", tt.Untracked()},
		{"恒定目标", tt.StaticEffects()},
		{"越界写", tt.OwnedWrites()},
	} {
		for _, at := range k.got {
			if strings.Contains(at, "iotgo-mygo/dashboard/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}

func TestKPIGrid(t *testing.T) {
	tiles := []KPI{{Label: "Revenue", Value: "$12k", Delta: "+8%", Points: []float64{1, 2}}}
	tt := uitest.Open(t, padded(func() { KPIGrid(tiles) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Revenue") || !tt.HasText("$12k") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMetricTile(t *testing.T) {
	tt := uitest.Open(t, padded(func() { MetricTile("Users", "1,200", "+8%", []float64{1, 2}, MetricTileOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Users") || !tt.HasText("1,200") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestGoalProgress(t *testing.T) {
	goals := []Goal{{Quarter: "Q1", Current: 80, Target: 100}}
	tt := uitest.Open(t, padded(func() { GoalProgress(goals, GoalProgressOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Q1") || !tt.HasText("80 of 100") || !tt.HasText("80%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRevenue(t *testing.T) {
	period := "Month"
	points := []Point{{Label: "Jan", Value: 10}, {Label: "Feb", Value: 20}}
	tt := uitest.Open(t, padded(func() {
		Revenue(points, "USD", &period, []string{"Month", "Year"}, RevenueOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Year")
	if period != "Year" {
		t.Errorf("period %q", period)
	}
	cues(t, before, sound.Select)
}

func TestUsers(t *testing.T) {
	points := []Point{{Label: "Jan", Value: 10}, {Label: "Feb", Value: 20}}
	tt := uitest.Open(t, padded(func() { Users(points, UsersOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Active users") || !tt.HasText("20") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestUsersNegative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.Render(func() {
		Users([]Point{{Label: "A", Value: 1}, {Label: "B", Value: -1}}, UsersOptions{})
	}, 500, 200, 1)
}

func TestConversion(t *testing.T) {
	stages := []FunnelStage{{Label: "Visits", Count: 100}, {Label: "Signups", Count: 20}}
	tt := uitest.Open(t, padded(func() { Conversion(stages, ConversionOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Visits") || !tt.HasText("20%") || !tt.HasText("20% overall") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestConversionZeroStage(t *testing.T) {
	stages := []FunnelStage{{Label: "Visits", Count: 100}, {Label: "Signups", Count: 0}, {Label: "Active", Count: 0}}
	tt := uitest.Open(t, padded(func() { Conversion(stages, ConversionOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("0%") || strings.Contains(strings.Join(tt.Texts(), " "), "NaN") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTraffic(t *testing.T) {
	sources := []Share{{Name: "Search", Share: 0.6}}
	tt := uitest.Open(t, padded(func() { Traffic(sources, TrafficOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Search") || !tt.HasText("60%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTopPages(t *testing.T) {
	pages := []PageView{{Path: "/home", Views: 100}}
	tt := uitest.Open(t, padded(func() { TopPages(pages, TopPagesOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("/home") || !tt.HasText("100") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRealtime(t *testing.T) {
	count := 10
	tt := uitest.Open(t, padded(func() {
		Realtime(count, RealtimeOptions{History: []int{4, 8, 10}})
	}), 500, 300)
	tt.Frame()
	if !tt.HasText("Visitors now") || !tt.HasText("10") {
		t.Fatalf("texts %q", tt.Texts())
	}
	count = 12
	rebuilt(t, tt)
	tt.Advance(time.Second)
	if !tt.HasText("12") || !tt.FrameRequested() {
		t.Errorf("count %q, pulse pending %v", tt.Texts(), tt.FrameRequested())
	}
	// 这条要的正是脉动永不停，套不上 settles，巡检断言补在收尾。
	quiet(t, tt)
	panics := func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic")
			}
		}()
		ui.Render(func() { Realtime(-1, RealtimeOptions{}) }, 500, 180, 1)
	}
	panics()
}

func TestActivityFeed(t *testing.T) {
	events := []Activity{{ID: "a", Text: "Deployed", Time: "2m ago"}}
	tt := uitest.Open(t, padded(func() { ActivityFeed(events, ActivityFeedOptions{}) }), 500, 180)
	settles(t, tt)
	events = append([]Activity{{ID: "n", Text: "New event", Time: "now"}}, events...)
	rebuilt(t, tt)
	if !tt.HasText("New event") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestLeaders(t *testing.T) {
	people := []Leader{{Name: "Ana", Score: 100}}
	tt := uitest.Open(t, padded(func() { Leaders(people, LeadersOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("1") || !tt.HasText("Ana") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestUptime(t *testing.T) {
	days := []UptimeDay{{Label: "Mon", Status: Up}, {Label: "Tue", Status: Down}}
	tt := uitest.Open(t, padded(func() { Uptime(days, UptimeOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("50.00% uptime") || !tt.HasText("Mon") || !tt.HasText("Tue") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestStatusGrid(t *testing.T) {
	services := []Service{{Name: "API", Status: Up}}
	tt := uitest.Open(t, padded(func() { StatusGrid(services, StatusGridOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("API") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestStatusGridRestylesOnRebuild(t *testing.T) {
	services := []Service{{Name: "API", Status: Up}}
	tt := uitest.Open(t, padded(func() { StatusGrid(services, StatusGridOptions{}) }), 500, 250)
	settles(t, tt)
	cell := rectOf(t, tt, "API")
	before := tt.Image().RGBAAt(int(cell.X+cell.W-4), int(cell.Y+cell.H/2))
	// 1.0 的状态色在装配时定下、不会自己补间，重建后格子才换上告警色。
	services[0].Status = Down
	rebuilt(t, tt)
	settles(t, tt)
	if after := tt.Image().RGBAAt(int(cell.X+cell.W-4), int(cell.Y+cell.H/2)); after == before {
		t.Error("outage did not restyle the cell")
	}
}

func TestIncident(t *testing.T) {
	events := []IncidentEvent{{Text: "Investigating", Time: "10:00"}}
	tt := uitest.Open(t, padded(func() { Incident("API outage", events, IncidentOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("API outage") || !tt.HasText("Investigating") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSLA(t *testing.T) {
	tt := uitest.Open(t, padded(func() { SLA(99.9, 99.5, SLAOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("99.90%") || !tt.HasText("Target 99.50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSLAValidation(t *testing.T) {
	panics := func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic")
			}
		}()
		ui.Render(func() { SLA(150, 99.5, SLAOptions{}) }, 500, 180, 1)
	}
	panics()
}

func TestRegions(t *testing.T) {
	regions := []RegionValue{{Name: "US", Value: 100}}
	tt := uitest.Open(t, padded(func() { Regions(regions, RegionsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("US") || !tt.HasText("100") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDevices(t *testing.T) {
	shares := []DeviceShare{{Kind: "Mobile", Share: 0.7}}
	tt := uitest.Open(t, padded(func() { Devices(shares, DevicesOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Mobile") || !tt.HasText("70%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCohortRestylesOnRebuild(t *testing.T) {
	rows := []CohortRow{{Label: "Jan", Values: []float64{1, 0.8, 0.6, 0.4, 0.2}}}
	tt := uitest.Open(t, padded(func() { Cohort(rows, CohortOptions{}) }), 500, 300)
	settles(t, tt)
	cell := rectOf(t, tt, "80%")
	before := tt.Image().RGBAAt(int(cell.X+4), int(cell.Y+cell.H/2))
	// 留存色的浓淡在装配时按数值定下，宿主改了数值要重建才换色。
	rows[0].Values[1] = 0.2
	rebuilt(t, tt)
	settles(t, tt)
	if after := tt.Image().RGBAAt(int(cell.X+4), int(cell.Y+cell.H/2)); after == before {
		t.Error("lower retention did not restyle the cell")
	}
}

func TestCohort(t *testing.T) {
	rows := []CohortRow{{Label: "Jan", Values: []float64{1, 0.8, 0.6, 0.4, 0.2}}}
	tt := uitest.Open(t, padded(func() { Cohort(rows, CohortOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Jan") || !tt.HasText("80%") {
		t.Errorf("texts %q", tt.Texts())
	}
}
