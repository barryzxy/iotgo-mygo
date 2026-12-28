package block

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// lags 是两行延迟：一行越线、一行没越，好让徽章与数字各说各的。
func lags() []ServiceLatency {
	return []ServiceLatency{
		{Name: "Gateway", Region: "eu-west", P50: 21, P95: 88, Spark: []float64{20, 24, 22, 31, 28}},
		{Name: "Ingest", Region: "us-east", P50: 140, P95: 620, Spark: []float64{120, 180, 260, 420, 610}},
	}
}

// 越线那一行才挂徽章、数字才转红：那条线由宿主的 Slow 定，块不自己猜。
func TestLatencyTableMarksSlow(t *testing.T) {
	selected := ""
	tt := uitest.Open(t, uitest.Padded(func() {
		LatencyTable(lags(), &selected, LatencyTableOptions{Slow: 400})
	}), 700, 300)
	if !tt.HasExactText("Degraded") {
		t.Errorf("越线那行没挂徽章：%q", tt.Texts())
	}
	if !tt.HasExactText("On time") {
		t.Errorf("没越线那行该是平实读数：%q", tt.Texts())
	}
	// 线拉到天上去时，一格徽章都不该有。
	tt = uitest.Open(t, uitest.Padded(func() {
		LatencyTable(lags(), &selected, LatencyTableOptions{Slow: 5000})
	}), 700, 300)
	if tt.HasExactText("Degraded") {
		t.Errorf("线以上还挂了徽章：%q", tt.Texts())
	}
}

// 点一行写回的是宿主的 selected，而选中那一格是从这个名字反推的：重装也不张冠李戴。
func TestLatencyTablePicks(t *testing.T) {
	selected := ""
	tt := uitest.Open(t, uitest.Padded(func() {
		LatencyTable(lags(), &selected, LatencyTableOptions{Slow: 400})
	}), 700, 300)
	if selected != "" {
		t.Fatalf("一开始就该没选中，却是 %q", selected)
	}
	selected = "Gateway"
	tt.Advance(10 * time.Millisecond)
	uitest.Click(t, tt, "Ingest")
	if selected != "Ingest" {
		t.Errorf("selected = %q，想要 Ingest", selected)
	}
	uitest.Rests(t, tt, "LatencyTable pick")
}

// 名字得一个是一个：重名会让反推选中格的人两头都选中。
func TestLatencyTableKeepsNamesApart(t *testing.T) {
	selected := ""
	uitest.Panics(t, "block: LatencyTable row 1 needs a name no other row has", func() {
		ui.Render(func() {
			LatencyTable([]ServiceLatency{{Name: "Gateway"}, {Name: "Gateway"}}, &selected, LatencyTableOptions{})
		}, 600, 300, 1)
	})
}
