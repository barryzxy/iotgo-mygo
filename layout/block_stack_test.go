package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// 这个件的全部价值就是「默认就留缝」：谁把 Gap 改回 0，标题和页签条就会贴成
// 一块，而调用点看不出少了什么。这里锁住竖排间距等于 theme.BlockGap。
func TestBlockStackLeavesGap(t *testing.T) {
	var want float32
	tt := ui.NewTester(func(c *ui.Context) {
		want = theme.BlockGap(c)
		BlockStack(c, func() {
			ui.Text(c, "Alpha")
			ui.Text(c, "Beta")
		})
	}, 300, 300)
	a, b := find(t, tt, "Alpha"), find(t, tt, "Beta")
	if got := b.Y - (a.Y + a.H); abs(got-want) > 0.5 {
		t.Errorf("block gap %v, want %v", got, want)
	}
}
