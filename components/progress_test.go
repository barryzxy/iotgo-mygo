package components

// progress_test.go 只管进度数字算得对不对、「不知道还要多久」时有没有闭嘴、
// 以及区域加载有没有真的等一下再显示。条的厚度、填充色、压暗曲线一概不断言。

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// 除零、超量、负数是宿主最常递进来的三种输入：负数要收成「不确定」而不是
// 一条倒着长的进度，超量要夹成满而不是让读屏念出 130%。
func TestProgressFractionClampsAndDivides(t *testing.T) {
	for _, tc := range []struct{ value, max, want float64 }{
		{50, 200, .25}, // 给了 Max 就换成按 Value/Max 算
		{0, 100, 0},
		{3, 0, 1}, // Max 为 0 不做除法，把 Value 本身当比例用
		{140, 100, 1},
		{-1, 0, -1},
		{-5, 100, -1}, // 负数一律是「不知道还要多久」
	} {
		if got := ProgressFraction(tc.value, tc.max); got != tc.want {
			t.Fatalf("ProgressFraction(%v, %v) = %v，应为 %v", tc.value, tc.max, got, tc.want)
		}
	}
}

// 不确定长度时不该编一个数出来：负值下百分比整段消失，而不是显示 -1% 或 0%。
func TestProgressUnknownHidesTheNumber(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		Progress(c, ProgressProps{Value: -1, Label: "正在连接", ShowValue: true})
	}))
	if !tt.HasText("正在连接") {
		t.Fatalf("Label 该画在条上方: %v", tt.Texts())
	}
	for _, s := range tt.Texts() {
		if strings.Contains(s, "%") {
			t.Fatalf("长度未知却显示了 %q", s)
		}
	}
}

// Format 收到的是算好的比例，不是原始的 Value：写「已完成 25%」这类文字的
// 宿主靠它自己乘，接错就变成「已完成 300%」。
func TestProgressFormatGetsFraction(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		Progress(c, ProgressProps{Value: 3, Max: 12, ShowValue: true,
			Format: func(f float64) string { return strconv.FormatFloat(f, 'g', 3, 64) }})
	}))
	if !tt.HasText("0.25") {
		t.Fatalf("Format 没拿到 3/12 算出的比例: %v", tt.Texts())
	}
}

// 条上方那行字是独立节点，得用 LabelledBy 指过去才算进条的名字：否则读屏
// 只念「45%」，不知道这是什么的 45%。
func TestProgressLabelNamesTheBar(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		Progress(c, ProgressProps{Value: .45, Label: "上传固件", ShowValue: true})
	}))
	if _, ok := tt.AccessByRole(ui.RoleProgress, "上传固件"); !ok {
		t.Fatalf("进度条没把 Label 认作自己的名字: %v", tt.AccessAll())
	}
}

// 区域加载要等过 LoadingDelay 才出指示、一结束就撤：刚点就闪一下的转圈比没有
// 更扰人，留在已经回来的数据上的转圈则是骗人。
func TestSpinOverlayWaitsThenShowsThenClears(t *testing.T) {
	loading := true
	tt := ui.NewTesterWith(column(func(c *ui.Context) {
		SpinOverlay(c, loading, SpinProps{Text: "正在读取点表"}, func() {
			ui.Text(c, "42 个寄存器")
		})
	}), 480, 360, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if !tt.HasText("42 个寄存器") {
		t.Fatal("刷新时旧内容该留在屏幕上，而不是整个换成一个转圈")
	}
	if tt.HasText("正在读取点表") {
		t.Fatal("刚进加载就出指示，LoadingDelay 白设了")
	}
	tt.Advance(theme.Effects().LoadingDelay)
	tt.Frame()
	if !tt.HasText("正在读取点表") {
		t.Fatal("过了 LoadingDelay 仍没出现转圈")
	}
	loading = false
	tt.Frame()
	if tt.HasText("正在读取点表") {
		t.Fatal("加载结束了转圈还留着")
	}
}
