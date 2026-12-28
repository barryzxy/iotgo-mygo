package block

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// crew 是四个人两种角色：搜得到、筛得动，点一格就写回宿主。
func crew() []Person {
	return []Person{
		{Name: "Ada", Role: "Ops", Detail: "on call this week", Status: display.PresenceOnline},
		{Name: "Bo", Role: "Ops", Status: display.PresenceAway},
		{Name: "Cy", Role: "Build", Detail: "owns the pipeline", Status: display.PresenceBusy},
		{Name: "Di", Role: "Build", Status: display.PresenceOffline},
	}
}

// dir 是三只宿主指针配一份名录：搜索、筛角色、选人都往宿主身上写。
func dir(people []Person, query, picked *string, roles *[]string) {
	TeamDirectory(people, query, picked, TeamDirectoryOptions{Roles: roles})
}

// 搜索框自己不被重做（每敲一键丢一次焦点就是它的症状），只有网格是那座岛。
func TestTeamDirectorySearches(t *testing.T) {
	query, picked, roles := "", "", []string{}
	tt := uitest.Open(t, uitest.Padded(func() {
		dir(crew(), &query, &picked, &roles)
	}), 700, 500)
	tt.Key(0, ui.KeyTab)
	tt.Type("pipeline")
	tt.Advance(20 * time.Millisecond)
	if query != "pipeline" {
		t.Errorf("query = %q，宿主那串搜索没接上", query)
	}
	// 那一句里含 pipeline 的只有 Cy：别的人下屏就是筛没生效。
	if !tt.HasExactText("Cy") || tt.HasExactText("Ada") {
		t.Errorf("搜完屏上的人不对：%q", tt.Texts())
	}
	tt.Type("zzz")
	tt.Advance(20 * time.Millisecond)
	if !tt.HasExactText("Nobody by that name") {
		t.Errorf("一个人都没剩下却没说话：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "TeamDirectory search")
}

// 勾一颗角色 chip 写回的是宿主的 roles：块自己不藏筛选状态。
func TestTeamDirectoryFiltersRoles(t *testing.T) {
	query, picked, roles := "", "", []string{}
	tt := uitest.Open(t, uitest.Padded(func() {
		dir(crew(), &query, &picked, &roles)
	}), 700, 500)
	uitest.Click(t, tt, "Build")
	tt.Advance(20 * time.Millisecond)
	if len(roles) != 1 || roles[0] != "Build" {
		t.Errorf("roles = %v，想要只剩 Build", roles)
	}
	if !tt.HasExactText("Cy") || tt.HasExactText("Bo") {
		t.Errorf("筛完屏上的人不对：%q", tt.Texts())
	}
	// 再勾一次取消：宿主的切片跟着清空，四个人都回来。
	uitest.Click(t, tt, "Build")
	tt.Advance(20 * time.Millisecond)
	if len(roles) != 0 {
		t.Errorf("roles = %v，再勾一次该清空", roles)
	}
	if !tt.HasExactText("Bo") {
		t.Errorf("取消筛选后 Bo 没回来：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "TeamDirectory role filter")
}

// 点一格卡写回宿主的 picked：边框因此换色，而整张网格不重排。
func TestTeamDirectoryPicks(t *testing.T) {
	query, picked, roles := "Ada", "", []string{}
	tt := uitest.Open(t, uitest.Padded(func() {
		dir(crew(), &query, &picked, &roles)
	}), 700, 500)
	uitest.Click(t, tt, "Ada")
	tt.Advance(20 * time.Millisecond)
	if picked != "Ada" {
		t.Errorf("picked = %q，想要 Ada", picked)
	}
	if !tt.HasExactText("on call this week") {
		t.Errorf("卡上那一句没上屏：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "TeamDirectory pick")
}

// 三只指针少一只就没法写回：搜索、筛选项、选人各占一只，块不留东西。
func TestTeamDirectoryNeedsState(t *testing.T) {
	query, picked := "", ""
	uitest.Panics(t, "block: TeamDirectory needs a query, a pick and a role list", func() {
		ui.Render(func() {
			TeamDirectory(crew(), &query, &picked, TeamDirectoryOptions{})
		}, 700, 500, 1)
	})
}
