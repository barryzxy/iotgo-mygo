package components

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// 录下一个组合键要说「写好了」，被冲突挡下的要说「不行」。
func TestHotkeyInputRecordCues(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		HotkeyInput(c, &value, HotkeyInputOptions{Conflicts: []string{"mod+k"}})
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
	tt := ui.NewTester(func(c *ui.Context) {
		HotkeyInput(c, &value, HotkeyInputOptions{ResetValue: "mod+k", AllowClear: true})
	}, 320, 120)
	tt.Frame()
	before := baseline()
	click(t, tt, "Clear shortcut")
	if value != "" {
		t.Fatalf("value %q, want empty", value)
	}
	cues(t, before, sound.Close)
	value = "mod+shift+k"
	tt.Frame()
	before = baseline()
	click(t, tt, "Reset shortcut")
	if value != "mod+k" {
		t.Fatalf("value %q, want mod+k", value)
	}
	cues(t, before, sound.Select)
}
