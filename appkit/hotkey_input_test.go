package appkit

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 录下一个组合键要说「写好了」，被冲突挡下的要说「不行」。
func TestHotkeyInputRecordCues(t *testing.T) {
	value := ""
	tt := uitest.Open(t, func() {
		HotkeyInput(&value, HotkeyInputOptions{Conflicts: []string{"mod+k"}})
	}, 320, 120)
	tt.Frame()
	if err := tt.Click("Press keys to record"); err != nil {
		t.Fatal(err)
	}
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyJ)
	tt.Frame()
	if value != "mod+j" {
		t.Fatalf("value %q, want mod+j", value)
	}
	cues(t, before, sound.Select)
	before = baseline()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if value != "mod+j" {
		t.Errorf("冲突的组合写进了值：%q", value)
	}
	cues(t, before, sound.Error)
}

// 清空与恢复默认原先全程静音，值却确实变了。
func TestHotkeyInputResetClearCues(t *testing.T) {
	value := "mod+shift+k"
	tt := uitest.Open(t, func() {
		HotkeyInput(&value, HotkeyInputOptions{ResetValue: "mod+k", AllowClear: true})
	}, 320, 120)
	tt.Frame()
	before := baseline()
	click(t, tt, "Clear shortcut")
	if value != "" {
		t.Fatalf("value %q, want empty", value)
	}
	cues(t, before, sound.Close)
}

// 恢复默认也要出声。1.0 的视图只装配一次，宿主在别处改 *value 不会让件重画，
// 所以这里重新挂一件：初值是 mod+shift+k，按一下复位键就该是 mod+k。
func TestHotkeyInputResetCue(t *testing.T) {
	value := "mod+shift+k"
	tt := uitest.Open(t, func() {
		HotkeyInput(&value, HotkeyInputOptions{ResetValue: "mod+k", AllowClear: true})
	}, 320, 120)
	tt.Frame()
	before := baseline()
	click(t, tt, "Reset shortcut")
	if value != "mod+k" {
		t.Fatalf("value %q, want mod+k", value)
	}
	cues(t, before, sound.Select)
}
