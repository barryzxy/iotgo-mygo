package main

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/block"
	"github.com/egoist/mygo/ui"
)

// tap 点一下再让时间走一小截：块写宿主指针、宿主指针镜像进信号，都要跑一轮才落定，
// 光 Frame 一次测的是「点下去了」，测不到「屏上换成新样子了」。
func tap(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("点不到%s: %v", name, err)
	}
	tt.Advance(20 * time.Millisecond)
}

// checkHandStatus 断的是块里那句读数跟着宿主的 at 走：示例写一次时刻，屏幕上的
// 「截至何时」就得换，抄成定值的写法在这里红。总览那句另外断最糟那一态说了算。
func checkHandStatus(t *testing.T, tt *ui.Tester) {
	if !tt.HasExactText("2 个服务要人看") {
		t.Errorf("总览没跟着最糟那态走：%q", tt.Texts())
	}
	want := handBlock.at.Add(8 * time.Hour).Format("2006-01-02 15:04")
	tap(t, tt, "推到下一班")
	if !tt.HasExactText("截至 " + want) {
		t.Errorf("写过 at 之后那句没换：%q", tt.Texts())
	}
}

// checkHandLatency 断两处：越过告警线那一行才挂徽章（Slow 那条线说了算），点一行
// 则把服务名写回宿主——块不存下标，重装也不会选错人。
func checkHandLatency(t *testing.T, tt *ui.Tester) {
	// 只越线那一行挂徽章：三行里只有一行 p95 过了 180。
	if n := countBadges(tt, "变慢了"); n != 1 {
		t.Errorf("屏上有 %d 枚告警徽章，想要 1", n)
	}
	tap(t, tt, "Console")
	if handBlock.svc != "Console" {
		t.Errorf("handBlock.svc = %q，想要 Console", handBlock.svc)
	}
}

// countBadges 数屏上恰好等于 want 的那几个文字。
func countBadges(tt *ui.Tester, want string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == want {
			n++
		}
	}
	return n
}

// checkHandGate 断的是那条承诺而不是屏上的字：有阻断项时发布那颗按不动，挪开阻断
// 项才落旗子，且结论跟着换成「已发布」。
func checkHandGate(t *testing.T, tt *ui.Tester) {
	if !tt.HasExactText("1 项还挡着") {
		t.Errorf("汇总没数阻断项：%q", tt.Texts())
	}
	tap(t, tt, "发布这一版")
	if handBlock.shipped {
		t.Fatal("还挂着阻断项就按下去了，Disabled 那条没生效")
	}
	tap(t, tt, "挪开那条阻断")
	if handBlock.gates[2].State != block.GatePassed {
		t.Fatalf("阻断项没挪开：%v", handBlock.gates[2].State)
	}
	// 告警项还在，所以结论换成「值得看一眼」而不是「可以发了」：两者不是一回事。
	if tt.HasExactText("1 项还挡着") {
		t.Errorf("挪开了阻断项而汇总还在挡：%q", tt.Texts())
	}
	tap(t, tt, "发布这一版")
	if !handBlock.shipped {
		t.Fatal("清干净了还按不动，发布那颗的绑法有问题")
	}
	if !tt.HasExactText("已发布") {
		t.Errorf("落完旗子结论没换：%q", tt.Texts())
	}
}

// checkHandPipeline 断步骤条与清单问的是同一个数：点一行把下标写回宿主，顶上那条
// 连线跟着挪；合计那一句吃的是全表之和，跑完几段就报几段。
func checkHandPipeline(t *testing.T, tt *ui.Tester) {
	tap(t, tt, "预发")
	if handBlock.stage != 1 {
		t.Errorf("handBlock.stage = %d，想要 1", handBlock.stage)
	}
	if !tt.HasExactText("共 42s") {
		t.Errorf("合计那句没上屏：%q", tt.Texts())
	}
	if !tt.HasExactText("pods 正在预热") {
		t.Errorf("那一段的备注没上屏：%q", tt.Texts())
	}
}

// checkHandReview 断的是「拼合层不抢别人的状态」：动作只写草稿，线程一条都不会多；
// 换文件写回的是宿主那个名字。
func checkHandReview(t *testing.T, tt *ui.Tester) {
	before := len(handBlock.thread)
	tap(t, tt, "批准")
	if handBlock.note != "已批准。" {
		t.Errorf("handBlock.note = %q，想要那句批准", handBlock.note)
	}
	if len(handBlock.thread) != before {
		t.Errorf("块替作者把评论发出去了：%v", handBlock.thread)
	}
	tap(t, tt, "README.md")
	if handBlock.file != "README.md" {
		t.Errorf("handBlock.file = %q，想要 README.md", handBlock.file)
	}
	if !tt.HasExactText("cleanup 得放在 defer 里。") {
		t.Errorf("既有评论没上屏：%q", tt.Texts())
	}
}

// checkHandTeam 断搜索与筛选都归宿主：勾一颗角色写回 handBlock.roles，屏上随之只剩
// 那一批人；点一格把名字写回 handBlock.who。
func checkHandTeam(t *testing.T, tt *ui.Tester) {
	tap(t, tt, "固件")
	if len(handBlock.roles) != 1 || handBlock.roles[0] != "固件" {
		t.Errorf("handBlock.roles = %v，想要只剩固件", handBlock.roles)
	}
	if !tt.HasExactText("Cy") || tt.HasExactText("Ada") {
		t.Errorf("筛完屏上的人不对：%q", tt.Texts())
	}
	tap(t, tt, "Cy")
	if handBlock.who != "Cy" {
		t.Errorf("handBlock.who = %q，想要 Cy", handBlock.who)
	}
}
