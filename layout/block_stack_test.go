package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 这个件的全部价值就是「默认就留缝」：谁把 Gap 改回 0，标题和页签条就会贴成
// 一块，而调用点看不出少了什么。这里锁住竖排间距等于 theme.BlockGap。
func TestBlockStackLeavesGap(t *testing.T) {
	var want float32
	tt := uitest.Open(t, func() {
		want = theme.BlockGap()
		BlockStack(func() {
			ui.Text("Alpha")
			ui.Text("Beta")
		})
	}, 300, 300)
	a, b := find(t, tt, "Alpha"), find(t, tt, "Beta")
	if got := b.Y - (a.Y + a.H); abs(got-want) > 0.5 {
		t.Errorf("block gap %v, want %v", got, want)
	}
	quiet(t, tt)
}
