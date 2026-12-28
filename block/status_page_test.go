package block

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/uitest"
)

// uptime 是一屏能讲的样例：两个服务、一格掉线、一条事件。
func uptime() []ServiceUptime {
	return []ServiceUptime{
		{Name: "Gateway", Detail: "eu-west", Status: dashboard.Up, Days: []dashboard.UptimeDay{
			{Label: "Mon", Status: dashboard.Up}, {Label: "Tue", Status: dashboard.Up},
		}},
		{Name: "Ingest", Detail: "us-east", Status: dashboard.Degraded, Notes: []string{"Backlog above the limit."}, Days: []dashboard.UptimeDay{
			{Label: "Mon", Status: dashboard.Up}, {Label: "Tue", Status: dashboard.Degraded},
		}},
	}
}

// 一句总览说的是「几个服务要人看」，所以它得跟着最糟那一态走，而不是数个数。
func TestStatusPageVerdict(t *testing.T) {
	at := time.Date(2026, 3, 4, 9, 5, 0, 0, time.UTC)
	tt := uitest.Open(t, uitest.Padded(func() {
		StatusPage(uptime(), &at, StatusPageOptions{})
	}), 620, 460)
	if !tt.HasExactText("1 service(s) need attention") {
		t.Errorf("总览没说中：texts %q", tt.Texts())
	}
	if !tt.HasExactText("Updated 2026-03-04 09:05") {
		t.Errorf("截至何时没上屏：%q", tt.Texts())
	}
	// 全好的那一屏换的是另一句话；两个服务都不出事才是 AllUp。
	tt = uitest.Open(t, uitest.Padded(func() {
		StatusPage([]ServiceUptime{{Name: "Gateway", Status: dashboard.Up}}, &at, StatusPageOptions{})
	}), 620, 300)
	if !tt.HasExactText("All systems operational") {
		t.Errorf("全绿那句没上屏：%q", tt.Texts())
	}
}

// 宿主写 at，那句「截至何时」跟着换：读数走的是镜像出来的信号，不是一次抄下的串。
func TestStatusPageFollowsHostTime(t *testing.T) {
	at := time.Date(2026, 3, 4, 9, 5, 0, 0, time.UTC)
	tt := uitest.Open(t, uitest.Padded(func() {
		StatusPage(uptime(), &at, StatusPageOptions{})
	}), 620, 460)
	at = at.Add(90 * time.Minute)
	tt.Advance(time.Second)
	if !tt.HasExactText("Updated 2026-03-04 10:35") {
		t.Errorf("改过 at 之后那句没换：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "StatusPage time")
}

// 有 Notes 才摆事件线；一条都没有时那行标题也不该出现。
func TestStatusPageSkipsEvents(t *testing.T) {
	at := time.Date(2026, 3, 4, 9, 5, 0, 0, time.UTC)
	tt := uitest.Open(t, uitest.Padded(func() {
		StatusPage([]ServiceUptime{{Name: "Gateway", Status: dashboard.Up}}, &at, StatusPageOptions{})
	}), 620, 300)
	if tt.HasExactText("Recent events") {
		t.Errorf("没有事件也摆了那行：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "StatusPage quiet")
}
