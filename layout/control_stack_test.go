package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// ControlStack 的价值全在「默认就留间距」：若哪天有人把 Gap 改回 0，两个按钮会
// 贴成一整块，这里锁住竖排间距等于 theme.ControlGap，防止默认档被悄悄抹掉。
func TestControlStackLeavesGap(t *testing.T) {
	var want float32
	tt := uitest.Open(t, func() {
		want = theme.ControlGap()
		ControlStack(func() {
			ui.Text("Alpha")
			ui.Text("Beta")
		})
	}, 300, 300)
	a, b := find(t, tt, "Alpha"), find(t, tt, "Beta")
	if got := b.Y - (a.Y + a.H); abs(got-want) > 0.5 {
		t.Errorf("vertical gap %v, want %v", got, want)
	}
	quiet(t, tt)
}
