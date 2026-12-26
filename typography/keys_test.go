package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestKbd(t *testing.T) {
	pressed := ui.NewSignal(false)
	tt := uitest.Open(t, func() { Kbd("S", pressed) }, 300, 200)
	before := find(t, tt, "S").Y
	// 按下是一次事件而不是每帧的询问：写信号，键帽自己跑完那一趟行程。
	pressed.Set(true)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("press did not start the replay")
	}
	tt.Advance(60 * time.Millisecond)
	if got := find(t, tt, "S").Y; got <= before {
		t.Errorf("cap moved from %v to %v", before, got)
	}
	settles(t, tt, "Kbd release")
	if got := find(t, tt, "S").Y; got != before {
		t.Errorf("cap rests at %v, want %v", got, before)
	}
	quiet(t, tt)
}

func TestKeyboardHintsAllowShortcuts(t *testing.T) {
	// 计数器只给测试自己读，视图里没人看它，所以不必换成信号。
	s, combo := 0, 0
	tt := uitest.Open(t, func() {
		Kbd("S", nil)
		KeyCombo([]string{"Ctrl", "K"}, nil)
		ui.Shortcut(0, ui.KeyS, func() {
			s++
		})
		ui.Shortcut(ui.Cmd, ui.KeyK, func() {
			combo++
		})
	}, 300, 200)
	tt.Key(0, ui.KeyS)
	tt.Key(ui.Cmd, ui.KeyK)
	if s != 1 || combo != 1 {
		t.Errorf("application actions: S %d, combo %d", s, combo)
	}
	quiet(t, tt)
}

func TestKeyCombo(t *testing.T) {
	matched := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		KeyCombo([]string{"Ctrl", "K"}, matched)
	}, 300, 200)
	ctrl, k := find(t, tt, "Ctrl").Y, find(t, tt, "K").Y
	matched.Set(true)
	tt.Frame()
	tt.Advance(45 * time.Millisecond)
	if find(t, tt, "Ctrl").Y <= ctrl {
		t.Error("first cap did not press")
	}
	tt.Advance(80 * time.Millisecond)
	if find(t, tt, "K").Y <= k {
		t.Error("second cap did not press")
	}
	settles(t, tt, "KeyCombo")
	if find(t, tt, "Ctrl").Y != ctrl || find(t, tt, "K").Y != k {
		t.Error("caps did not return to rest")
	}
	panics(t, "KeyCombo labels", func() {
		ui.Render(func() { KeyCombo(nil, nil) }, 10, 10, 1)
	})
	quiet(t, tt)
}
