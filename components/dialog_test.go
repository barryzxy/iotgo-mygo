package components

// dialog_test.go 只管对话框的「关」这一件事：谁点了算关、挡不挡得住、没开的时候
// 是不是什么都没画。圆角、投影、标题字号一概不断言。

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDialogCloseButtonReportsDismiss(t *testing.T) {
	// 右上角的关闭按钮必须既把 *open 落地、又把 dismissed 报给宿主，
	// 否则宿主没法在关掉时丢掉草稿。
	open := true
	var dismissed bool
	tt := newTester(t, column(func(c *ui.Context) {
		// 逐帧累计：dismissed 只在关掉的那一帧为真，但 Dialog 每帧都得画。
		if Dialog(c, &open, DialogProps{Title: "编辑点表"}, func() {
			ui.Text(c, "寄存器 40001")
		}) {
			dismissed = true
		}
	}))
	if !tt.HasText("编辑点表") || !tt.HasText("寄存器 40001") {
		t.Fatal("对话框开着却没画出标题或内容")
	}
	if dismissed {
		t.Fatal("没人在这一帧关掉它")
	}
	click(t, tt, "Close")
	if open {
		t.Fatal("点了关闭却没把 open 落地")
	}
	if !dismissed {
		t.Fatal("关闭按钮没报 dismissed，宿主等不到收尾的那一帧")
	}
	// 关掉之后再来一帧，标题不该还在。
	tt.Frame()
	if tt.HasText("编辑点表") {
		t.Fatal("已经关了却还画着")
	}
}

func TestDialogPersistentKeepsItOpen(t *testing.T) {
	// 草稿没保存时点关闭不该关掉，也不该报 dismissed——报了就等于替宿主做了决定。
	open := true
	var dismissed bool
	tt := newTester(t, column(func(c *ui.Context) {
		if Dialog(c, &open, DialogProps{Title: "未保存的参数", Persistent: true}, func() {
			ui.Text(c, "从站 1")
		}) {
			dismissed = true
		}
	}))
	click(t, tt, "Close")
	if !open {
		t.Fatal("Persistent 没拦住关闭")
	}
	if dismissed {
		t.Fatal("拦下了还报 dismissed")
	}
}

func TestDialogEscapeReportsDismiss(t *testing.T) {
	// Escape 是原生处理的：外壳得把它同样报上去，不然键盘关掉的对话框
	// 在宿主那里就成了「没关干净」。
	open := true
	var dismissed bool
	tt := newTester(t, column(func(c *ui.Context) {
		if Dialog(c, &open, DialogProps{Title: "确认下发"}, func() {
			ui.Text(c, "12 台设备")
		}) {
			dismissed = true
		}
	}))
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if !dismissed {
		t.Fatalf("按 Escape 没报 dismissed: %v", tt.Texts())
	}
	if open {
		t.Fatal("按 Escape 还开着")
	}
}

func TestDialogNoCloseSkipsButton(t *testing.T) {
	// NoClose 是给自带「取消/确定」的表单用的：这时候多一个关闭按钮
	// 就是两个出口，用户不知道按哪个才算放弃。
	open := true
	tt := newTester(t, column(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{Title: "选择端口", NoClose: true}, func() {
			ui.Text(c, "COM3")
		})
	}))
	if _, ok := tt.Access("Close"); ok {
		t.Fatal("NoClose 还是画了关闭按钮")
	}
}

func TestDialogPanicsWithoutOpen(t *testing.T) {
	// open 传 nil 是宿主写错了，按 Sheet 的约定直接 panic，不能悄悄什么都不画。
	var panicked any
	func() {
		defer func() { panicked = recover() }()
		newTester(t, column(func(c *ui.Context) {
			Dialog(c, nil, DialogProps{Title: "不该出现"}, func() {})
		}))
	}()
	if panicked == nil {
		t.Fatal("约定是 panic，却悄悄什么都不画")
	}
}
