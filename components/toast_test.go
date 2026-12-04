package components

// toast_test.go 只管「投出去的提示真的出现了、点得掉」，以及 Tone 与原生
// Type 字符串两端对得上。卡片颜色、圆角、淡出曲线一概不断言。

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToastTypeRoundTripsTones(t *testing.T) {
	// 投递处写的是 Tone，外观处读的是 ui.Toast.Type：中间隔着原生，
	// 两端对不上就会出现「报错了却画成中性」。
	for _, tone := range []Tone{ToneNeutral, ToneInfo, ToneSuccess, ToneWarning, ToneDanger} {
		if got := ToastTone(ToastType(tone)); got != tone {
			t.Fatalf("%v 转出去再转回来成了 %v", tone, got)
		}
	}
	// 别的来源写的 Type（宿主自己 AddToast）认不出时落到中性，不该猜成危险。
	if got := ToastTone("failed"); got != ToneNeutral {
		t.Fatalf("认不出的 Type 落到 %v", got)
	}
}

func TestToastShowsUntilClosed(t *testing.T) {
	// Timeout 为负是「直到被关闭」：长任务进度的提示不该自己溜走。
	tt := newTester(t, column(func(c *ui.Context) {
		if Button(c, "开始扫描", ButtonProps{}).Clicked() {
			Toast(c, ToastProps{ID: "scan", Title: "正在扫描 192.168.1.0/24", Tone: ToneInfo, Timeout: -1})
		}
		ToastViewport(c, ToastViewportProps{})
	}))
	if tt.HasText("正在扫描 192.168.1.0/24") {
		t.Fatal("还没投提示就画出来了")
	}
	click(t, tt, "开始扫描")
	if !tt.HasText("正在扫描 192.168.1.0/24") {
		t.Fatalf("投了提示却没画出来: %v", tt.Texts())
	}
	// 原生只给 Escape 关闭，外壳必须补一个鼠标点得到的出口。
	click(t, tt, "Close")
	if tt.HasText("正在扫描 192.168.1.0/24") {
		t.Fatal("点了关闭，提示还在")
	}
}

func TestToastActionRunsOnceAndCloses(t *testing.T) {
	// 「撤销」这类动作：跑一次、并且把提示收掉；反复重绘不该重复触发。
	var undone int
	tt := newTester(t, column(func(c *ui.Context) {
		if Button(c, "删除点表", ButtonProps{}).Clicked() {
			Toast(c, ToastProps{
				ID: "deleted", Title: "已删除 3 个点", Tone: ToneDanger,
				Action: "撤销", OnAction: func() { undone++ }, Timeout: -1,
			})
		}
		ToastViewport(c, ToastViewportProps{})
	}))
	click(t, tt, "删除点表")
	click(t, tt, "撤销")
	if undone != 1 {
		t.Fatalf("一次点击跑了 %d 次 OnAction", undone)
	}
	if tt.HasText("已删除 3 个点") {
		t.Fatal("动作跑完提示该收掉")
	}
}

func TestToastSameIDReplacesNotStacks(t *testing.T) {
	// 同 ID 是「改这一条」而不是再叠一条：进度提示靠这个不堆满窗口。
	tt := newTester(t, column(func(c *ui.Context) {
		b1 := Button(c, "开始上传", ButtonProps{}).Clicked()
		b2 := Button(c, "又传了一次", ButtonProps{}).Clicked()
		if b1 {
			Toast(c, ToastProps{ID: "up", Title: "上传中 1/3", Timeout: -1})
		}
		if b2 {
			Toast(c, ToastProps{ID: "up", Title: "上传中 2/3", Timeout: -1})
		}
		ToastViewport(c, ToastViewportProps{})
	}))
	click(t, tt, "开始上传")
	click(t, tt, "又传了一次")
	if !tt.HasText("上传中 2/3") {
		t.Fatalf("同 ID 没改成新文字: %v", tt.Texts())
	}
	if tt.HasText("上传中 1/3") {
		t.Fatal("同一条提示叠成了两条")
	}
}
