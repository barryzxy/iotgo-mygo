package dashboard

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChurn(t *testing.T) {
	points := []Point{{Label: "Jan", Value: 2}, {Label: "Feb", Value: 3}}
	tt := uitest.Open(t, padded(func() { Churn(3, points, ChurnOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Churn rate") || !tt.HasText("3.0%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestChurnHistoryValidation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.Render(func() {
		Churn(3, []Point{{Label: "A", Value: -1}, {Label: "B", Value: 120}}, ChurnOptions{})
	}, 500, 200, 1)
}

func TestMRR(t *testing.T) {
	tt := uitest.Open(t, padded(func() { MRR(1000, 100, 50, 25, "USD", MRROptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("USD 1,000.00") || !tt.HasText("Expansion") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMRRCopy(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		MRR(1000, 100, 50, 25, "USD", MRROptions{New: "New money", Expansion: "Expanded", Churn: "Lost"})
	}), 500, 250)
	settles(t, tt)
	if !tt.HasText("New money") || !tt.HasText("Expanded") || !tt.HasText("Lost") {
		t.Errorf("custom labels %q", tt.Texts())
	}
}

func TestRangeBar(t *testing.T) {
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(7 * 24 * time.Hour)
	compare := false
	tt := uitest.Open(t, padded(func() { RangeBar(&start, &end, &compare, RangeBarOptions{}) }), 600, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Previous")
	if start.Day() != 24 {
		t.Errorf("start %v", start)
	}
	click(t, tt, "Compare")
	if !compare {
		t.Error("compare not enabled")
	}
	cues(t, before, sound.Select, sound.Select)
}

// 翻页与勾选得看得见：日期文本、天数 chip 与 Compare 的勾选态原先读的都是装配那
// 一眼的值——指针翻了页脸上仍是旧日期，宿主把区间收成一天 chip 也不回到单数。
func TestRangeBarReadsFollowTheRange(t *testing.T) {
	start := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 7)
	compare := false
	tt := uitest.Open(t, padded(func() { RangeBar(&start, &end, &compare, RangeBarOptions{}) }), 600, 180)
	settles(t, tt)
	if !exact(tt, "Oct 1, 2026 – Oct 8, 2026") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Next")
	settles(t, tt)
	if !exact(tt, "Oct 8, 2026 – Oct 15, 2026") {
		t.Errorf("翻了一页，日期仍是 %q", tt.Texts())
	}
	// 宿主在外面把区间改成一天，chip 要从复数回到单数。
	start, end = time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC)
	tt.Advance(2 * time.Second)
	if !exact(tt, "1 day") {
		t.Errorf("收成一天后 chip 仍是 %q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Compare")
	if !ok {
		t.Fatal("没有 Compare 按钮")
	}
	if info.Checked {
		t.Fatal("没勾就报了选中")
	}
	click(t, tt, "Compare")
	settles(t, tt)
	if info, _ := tt.AccessByRole(ui.RoleButton, "Compare"); !info.Checked {
		t.Error("勾上之后仍报未选")
	}
	if !compare {
		t.Error("镜像没把值写回宿主")
	}
	quiet(t, tt)
}

func TestRangeBarDST(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 11, 2, 0, 0, 0, 0, zone)
	end := start.AddDate(0, 0, 7)
	compare := false
	tt := uitest.Open(t, padded(func() { RangeBar(&start, &end, &compare, RangeBarOptions{}) }), 600, 180)
	settles(t, tt)
	click(t, tt, "Next")
	if start.Day() != 9 {
		t.Errorf("start %v", start)
	}
}

// 刷新一次重做一次正文，并敲一声 Tap。
func TestWidgetFrame(t *testing.T) {
	runs := 0
	tt := uitest.Open(t, padded(func() {
		WidgetFrame("Revenue", WidgetFrameOptions{}, func() { runs++; ui.Text("Body") })
	}), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Widget actions")
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if runs != 2 {
		t.Errorf("runs %d, want 2", runs)
	}
	cues(t, before, sound.Tap)
}

func TestWidgetGrid(t *testing.T) {
	titles := []string{"Alpha", "Beta"}
	tt := uitest.Open(t, padded(func() { WidgetGrid(&titles, WidgetGridOptions{}) }), 500, 300)
	settles(t, tt)
	a, _ := tt.Find("Alpha")
	b, _ := tt.Find("Beta")
	before := baseline()
	tt.Press(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Release(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	if !slices.Equal(titles, []string{"Beta", "Alpha"}) {
		t.Errorf("titles %v", titles)
	}
	cues(t, before, sound.Drop)
}

func TestWidgetGridUpward(t *testing.T) {
	titles := []string{"Alpha", "Beta"}
	tt := uitest.Open(t, padded(func() { WidgetGrid(&titles, WidgetGridOptions{}) }), 500, 300)
	settles(t, tt)
	a, _ := tt.Find("Alpha")
	b, _ := tt.Find("Beta")
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Release(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Frame()
	if !slices.Equal(titles, []string{"Beta", "Alpha"}) {
		t.Errorf("titles %v", titles)
	}
}

func TestWidgetGridIsolation(t *testing.T) {
	aTitles := []string{"Alpha", "Beta"}
	bTitles := []string{"Gamma", "Alpha"}
	tt := uitest.Open(t, padded(func() {
		// 两张网格各自钉在带 key 的列里：跨网格的拖拽值必须被 gridID 挡住。
		ui.Column().Key("grid-a").Children(func() { WidgetGrid(&aTitles, WidgetGridOptions{}) })
		ui.Column().Key("grid-b").Children(func() { WidgetGrid(&bTitles, WidgetGridOptions{}) })
	}), 500, 450)
	settles(t, tt)
	a, _ := tt.Find("Alpha")
	g, _ := tt.Find("Gamma")
	tt.Press(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(ui.Point{X: g.X + g.W/2, Y: g.Y + g.H/2})
	tt.Release(ui.Point{X: g.X + g.W/2, Y: g.Y + g.H/2})
	tt.Frame()
	if !slices.Equal(aTitles, []string{"Alpha", "Beta"}) || !slices.Equal(bTitles, []string{"Gamma", "Alpha"}) {
		t.Errorf("cross-grid drop: A %v B %v", aTitles, bTitles)
	}
}

func TestReportExport(t *testing.T) {
	format, exported := "PDF", false
	tt := uitest.Open(t, padded(func() {
		ReportExport(&format, []string{"PDF", "CSV"}, &exported, ReportExportOptions{})
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "CSV")
	click(t, tt, "Export")
	if format != "CSV" || !exported {
		t.Errorf("format %q exported %v", format, exported)
	}
	cues(t, before, sound.Select, sound.Success)
}

func TestInsights(t *testing.T) {
	cards := []Insight{{Title: "Growth", Body: "Revenue rose"}}
	tt := uitest.Open(t, padded(func() { Insights(cards, InsightsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Growth") || !tt.HasText("Revenue rose") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAnomaly(t *testing.T) {
	points := []Point{{Label: "A", Value: 1}, {Label: "B", Value: 3}}
	tt := uitest.Open(t, padded(func() { Anomaly(points, []int{1}, AnomalyOptions{}) }), 500, 250)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("anomaly point does not pulse")
	}
	// 这条要的就是脉动不停，不能走 settles，巡检断言补在收尾。
	quiet(t, tt)
}

func TestAnomalyPosition(t *testing.T) {
	points := []Point{{Label: "A", Value: 1}, {Label: "B", Value: 3}}
	tt := uitest.Open(t, padded(func() { Anomaly(points, []int{1}, AnomalyOptions{}) }), 500, 400)
	tt.Advance(2 * time.Second)
	head, row := rectOf(t, tt, "1 flagged"), rectOf(t, tt, "B")
	ink := ui.LightTheme().Danger
	img := tt.Image()
	red := func(x0, x1 int) int {
		n := 0
		for y := int(head.Y + head.H); y < int(row.Y); y++ {
			for x := x0; x < x1; x++ {
				if got := img.RGBAAt(x, y); got.R == ink.R && got.G == ink.G && got.B == ink.B {
					n++
				}
			}
		}
		return n
	}
	if right, left := red(int(head.X+head.W)-40, int(head.X+head.W)), red(10, 60); right == 0 || left != 0 {
		t.Errorf("flag should sit at the last point: right %d, left %d", right, left)
	}
	// 同 TestAnomaly：告警点会一直请求下一帧，套不上 settles，巡检断言补在收尾。
	quiet(t, tt)
}

func TestAnomalyOffscreenValidation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	uitest.Open(t, func() {
		ui.Box().Style(s.Height(1000))
		Anomaly([]Point{{Label: "A", Value: 1}, {Label: "B", Value: 2}}, []int{-1}, AnomalyOptions{})
	}, 500, 100)
}

func TestScorecard(t *testing.T) {
	goals := []ScoreGoal{{Label: "Revenue", Current: 100, Target: 100}}
	tt := uitest.Open(t, padded(func() { Scorecard(goals, ScorecardOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Revenue") || !tt.HasText("Met") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestHealthRing(t *testing.T) {
	tt := uitest.Open(t, padded(func() { HealthRing(90, HealthRingOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Health") || !exact(tt, "90") || !tt.HasText("Healthy") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestServerLoad(t *testing.T) {
	tt := uitest.Open(t, padded(func() { ServerLoad(60, 70, ServerLoadOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("CPU") || !tt.HasText("60%") || !tt.HasText("70%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestQueue(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Queue(3, 2, QueueOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Waiting") || !tt.HasText("Running") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestErrorRate(t *testing.T) {
	tt := uitest.Open(t, padded(func() { ErrorRate(3, 2, ErrorRateOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("errors per minute") || !tt.HasText("Limit 2") || !tt.HasText("Over limit") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestErrorRateLimitLine(t *testing.T) {
	for _, limit := range []float64{2, 1e9} {
		tt := uitest.Open(t, padded(func() { ErrorRate(3, limit, ErrorRateOptions{}) }), 500, 300)
		settles(t, tt)
		r := rectOf(t, tt, "3.0")
		ink, img, n := ui.LightTheme().Text, tt.Image(), 0
		for y := int(r.Y + r.H + 8); y < int(r.Y+r.H+100); y++ {
			for x := int(r.X); x < int(r.X)+20; x++ {
				if got := img.RGBAAt(x, y); got.R == ink.R && got.G == ink.G && got.B == ink.B {
					n++
				}
			}
		}
		if limit == 2 && n == 0 {
			t.Error("limit line missing")
		}
		if limit == 1e9 && n == 0 {
			t.Error("a far limit should still draw at the top of the chart")
		}
	}
}

func TestLatency(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Latency(10, 20, 30, LatencyOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("p50") || !tt.HasText("20 ms") || !tt.HasText("30 ms") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSignups(t *testing.T) {
	days := []SignupDay{{Label: "Mon", Count: 10}}
	tt := uitest.Open(t, padded(func() { Signups(days, SignupsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Mon") || !tt.HasText("10") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestNPSWidget(t *testing.T) {
	tt := uitest.Open(t, padded(func() { NPSWidget(80, 0, 20, NPSWidgetOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("NPS 60") || !tt.HasText("Promoters") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestNPSWidgetOverflow(t *testing.T) {
	tt := uitest.Open(t, padded(func() { NPSWidget(math.MaxInt, 0, 0, NPSWidgetOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("NPS 100") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestNPSWidgetRounding(t *testing.T) {
	tt := uitest.Open(t, padded(func() { NPSWidget(100000000000314187, 0, 0, NPSWidgetOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("NPS 100") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWelcomeBanner(t *testing.T) {
	tt := uitest.Open(t, padded(func() { WelcomeBanner("Good morning", "3 tasks today", WelcomeBannerOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Good morning") || !tt.HasText("3 tasks today") {
		t.Errorf("texts %q", tt.Texts())
	}
}
