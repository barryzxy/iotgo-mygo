package appkit

import (
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 按钮的标签与点击都得从表里来：宿主不该再自己写一遍名字、自己轮询 Clicked。
func TestActionButtonRunsTheAction(t *testing.T) {
	runs := 0
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm", Default: "f1", Run: func() { runs++ }})
	tt := uitest.Open(t, func() {
		ActionButton(b, "comm", ActionButtonOptions{})
	}, 300, 200)
	if !tt.HasText("Comm") {
		t.Fatalf("the action's label never reached the face: %q", tt.Texts())
	}
	if err := tt.Click("Comm"); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Errorf("clicking ran the action %d times, want 1", runs)
	}
}

// 鼠标与键盘必须跑同一个 Run：动作实现只有一处，两条路才不会各自漂移。
func TestActionButtonSharesOneRunWithTheKey(t *testing.T) {
	runs := 0
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm", Default: "f1", Run: func() { runs++ }})
	tt := uitest.Open(t, func() {
		ActionButton(b, "comm", ActionButtonOptions{})
		b.Dispatch()
	}, 300, 200)
	tt.Frame()
	tt.Key(0, ui.KeyF1)
	if runs != 1 {
		t.Fatalf("the key ran it %d times, want 1", runs)
	}
	if err := tt.Click("Comm"); err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Errorf("after a key and a click it had run %d times, want 2", runs)
	}
}

// 动作说做不了时按钮必须真的点不动：脸上灰着、处理器照跑，是表驱动最容易漏的洞。
func TestActionButtonGreysOutWithTheAction(t *testing.T) {
	// 能不能做是会变的值，1.0 里就得是信号：按钮把它绑在 Disabled 上，
	// 翻一下当场生效，而不是等下一次重建才跟上。
	runs := 0
	on := ui.NewSignal(false)
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm", Enabled: on.Get, Run: func() { runs++ }})
	tt := uitest.Open(t, func() {
		ActionButton(b, "comm", ActionButtonOptions{})
	}, 300, 200)
	tt.Frame()
	if err := tt.Click("Comm"); err != nil {
		t.Fatal(err)
	}
	if runs != 0 {
		t.Fatalf("an unavailable action ran %d times, want 0", runs)
	}
	on.Set(true)
	tt.Frame()
	if err := tt.Click("Comm"); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Errorf("once available it had run %d times, want 1", runs)
	}
}

// 用户在设置页改了键，按钮说出来的键位要跟着换：键串抄了第二遍的地方就是这里会落后。
func TestActionButtonKeyTracking(t *testing.T) {
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm", Default: "f2"})
	tt := uitest.Open(t, func() {
		ActionButton(b, "comm", ActionButtonOptions{})
	}, 300, 200)
	tt.Frame()
	said := describe(t, tt, "Comm")
	if !strings.Contains(said, "F2") {
		t.Fatalf("the button describes itself as %q, which misses the default key", said)
	}
	if !b.SetKeys("comm", "f8") {
		t.Fatal("the override was refused")
	}
	tt.Frame()
	if said = describe(t, tt, "Comm"); !strings.Contains(said, "F8") || strings.Contains(said, "F2") {
		t.Errorf("after rebinding the button still says %q", said)
	}
}

// 没绑键的动作仍要有一句可念的说明，否则读屏的人只听到一个名字。
func TestActionButtonFallsBackToTheHint(t *testing.T) {
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm", Hint: "Toggles the port", Run: func() {}})
	tt := uitest.Open(t, func() {
		ActionButton(b, "comm", ActionButtonOptions{})
	}, 300, 200)
	tt.Frame()
	if said := describe(t, tt, "Comm"); said != "Toggles the port" {
		t.Errorf("an unbound action describes itself as %q, want its hint", said)
	}
}

// 打错的 ID 必须当场崩在这里，而不是让界面上凭空少一个按钮。
func TestActionButtonRejectsUnknownAction(t *testing.T) {
	b := hotkey.NewBindings(hotkey.Action{ID: "comm", Label: "Comm"})
	defer func() {
		if recover() == nil {
			t.Error("an unregistered action id drew nothing instead of failing")
		}
	}()
	ui.Render(func() { ActionButton(b, "nope", ActionButtonOptions{}) }, 10, 10, 1)
}

// describe reads what a control tells a screen reader.
func describe(t *testing.T, tt *ui.Tester, name string) string {
	t.Helper()
	// 描述在无障碍树上，按名字取一条就够：beta.15 把 Tester.Access() 那棵内部树
	// 收成了公开的几个查询，AccessNamed 匹配的仍是同一个 Label。
	info, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("%s is not in the tree: %v", name, tt.Texts())
	}
	return info.Description
}
