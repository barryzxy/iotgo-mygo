package block

import (
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

// gates 是同一份清单的两个版本：多一项挡着的，和只剩告警的。
func gates(blocking bool) []GateCheck {
	list := []GateCheck{
		{Name: "Tests", Detail: "412 passed", State: GatePassed},
		{Name: "Flakes", Detail: "two retries", State: GateWarned},
	}
	if blocking {
		list = append(list, GateCheck{Name: "Migrations", Detail: "one pending", State: GateBlocked})
	}
	return list
}

// 有阻断项时那颗发布按钮按不动：断的是宿主那个旗子没被写，而不是数屏上的字。
func TestReleaseGateBlocksShip(t *testing.T) {
	decided := false
	tt := uitest.Open(t, uitest.Padded(func() {
		ReleaseGate(gates(true), &decided, ReleaseGateOptions{})
	}), 620, 360)
	uitest.Click(t, tt, "Ship it")
	if decided {
		t.Error("还有阻断项就按下去了")
	}
	if !tt.HasExactText("1 check(s) still blocking") {
		t.Errorf("汇总没说出挡着的数目：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "ReleaseGate blocked")
}

// 清干净之后就剩告警：按钮按得动，一按写的是宿主的 decided。
func TestReleaseGateShipsWhenClear(t *testing.T) {
	decided := false
	tt := uitest.Open(t, uitest.Padded(func() {
		ReleaseGate(gates(false), &decided, ReleaseGateOptions{})
	}), 620, 300)
	if !tt.HasExactText("1 check(s) worth a look") {
		t.Errorf("只剩告警时该说数目：%q", tt.Texts())
	}
	uitest.Click(t, tt, "Ship it")
	if !decided {
		t.Error("按下去了却没写宿主的 decided")
	}
	// 结论那一句跟着宿主那个数换了：岛重了一次，不是字本来就在那。
	if !tt.HasExactText("Shipped") {
		t.Errorf("发布后结论没换：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "ReleaseGate shipped")
}

// 文案全走 Options：三态的名、两颗按钮的话，宿主递什么就显什么。
func TestReleaseGateWords(t *testing.T) {
	decided := false
	tt := uitest.Open(t, uitest.Padded(func() {
		ReleaseGate(gates(true), &decided, ReleaseGateOptions{
			Ship: "Ship the build", Copy: "Copy the gate", States: [...]string{"Green", "Watch", "Stuck"},
		})
	}), 620, 300)
	for _, want := range []string{"Ship the build", "Copy the gate", "Stuck", "Migrations"} {
		if !strings.Contains(strings.Join(tt.Texts(), "\n"), want) {
			t.Errorf("屏上找不到 %q：%q", want, tt.Texts())
		}
	}
	uitest.Rests(t, tt, "ReleaseGate words")
}

// 抄清单那句是整表的纯文本：一态一行，抄进工单还读得通。
func TestReleaseGateListText(t *testing.T) {
	o := ReleaseGateOptions{Title: "Release readiness"}
	for i, word := range [...]string{"Passed", "Warning", "Blocking"} {
		o.States[i] = word
	}
	got := gateList(gates(true), o)
	for _, want := range []string{"Passed: Tests", "Warning: Flakes — two retries", "Blocking: Migrations"} {
		if !strings.Contains(got, want) {
			t.Errorf("清单少了 %q：\n%s", want, got)
		}
	}
}
