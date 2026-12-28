package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// checkHandWall 断的是「页里没有第二个真相」：示例写一次实时数，顶栏与格子里那两个
// 数一起跟上；换一次料，视口里那一排重来了。断的是宿主的数与屏上跟到的字。
func checkHandWall(t *testing.T, tt *ui.Tester) {
	tap(t, tt, "推一波请求")
	if handScreen.live != 1620 {
		t.Errorf("handScreen.live = %d，想要 1620", handScreen.live)
	}
	if !tt.HasExactText("1620") {
		t.Errorf("宿主写了新数而屏上没跟到：%q", tt.Texts())
	}
	tap(t, tt, "加一排宽格")
	if !handScreen.wide {
		t.Fatalf("宽窄那面旗子没翻：wide = %v", handScreen.wide)
	}
	// 跨整排那一格换的是内容：StatusGrid 里那句读数只有换了料才会出现在屏上（用
	// HasText 而不是 HasExactText：那一行把状态名与读数拼成一句，措辞归 dashboard）。
	if !tt.HasText("证书过期") {
		t.Errorf("换料之后那一格没重来：%q", tt.Texts())
	}
}

// checkHandDesk 点的是三处宿主指针：入口下标、已选筛选、页码。表里那两行按页码取料，
// 所以「翻到最后一页」还得看见只有最后一页才有的那台设备——只断言 page==4 的话，
// 正文没跟着翻页重画也照样绿。
func checkHandDesk(t *testing.T, tt *ui.Tester) {
	tap(t, tt, "值班")
	if handScreen.section != 1 {
		t.Errorf("handScreen.section = %d，想要 1", handScreen.section)
	}
	tap(t, tt, "在线")
	if len(handScreen.filters) != 1 || handScreen.filters[0].Option != "在线" {
		t.Errorf("筛选没落到宿主手里：%v", handScreen.filters)
	}
	tap(t, tt, "翻到最后一页")
	if handScreen.page != 4 {
		t.Fatalf("handScreen.page = %d，想要 4", handScreen.page)
	}
	if !tt.HasExactText(deskNames[6]) {
		t.Errorf("翻页之后正文还是头一页那批：%q", tt.Texts())
	}
	tap(t, tt, deskNames[6])
	if handScreen.chosen != 0 {
		t.Errorf("handScreen.chosen = %d，想要 0", handScreen.chosen)
	}
}

// checkHandWindow 断两处：不脏时那一横按不动（页没递自己的手给宿主），脏了之后
// 「保存」「放弃」各叫各的、且都把宿主那个脏标志收回去。示例数的是次数，不是屏上的字。
func checkHandWindow(t *testing.T, tt *ui.Tester) {
	if err := tt.Click("保存"); err == nil {
		t.Error("没改动也按得动保存")
	}
	if handScreen.saved != 0 {
		t.Fatalf("不脏就叫了宿主的 Apply：saved = %d", handScreen.saved)
	}
	tap(t, tt, "改一条设置")
	tap(t, tt, "保存")
	if handScreen.saved != 1 || handScreen.dirty {
		t.Errorf("保存之后 saved = %d, dirty = %v，想要 1 与 false", handScreen.saved, handScreen.dirty)
	}
	tap(t, tt, "改一条设置")
	tap(t, tt, "放弃")
	if handScreen.undone != 1 || handScreen.dirty {
		t.Errorf("放弃之后 undone = %d, dirty = %v，想要 1 与 false", handScreen.undone, handScreen.dirty)
	}
}
