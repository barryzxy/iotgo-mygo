package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 键串解析与格式化必须互为逆运算：HotkeyInput 录制的结果要能原样喂回 Hotkey 显示。
func TestHotkeyRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		keys     string
		platform HotkeyPlatform
		want     string
	}{
		{"mod+shift+k", HotkeyOther, "mod+shift+k"},
		{"mod+k", HotkeyApple, "mod+k"},
		{"mod+shift+k", HotkeyApple, "mod+shift+k"},
		{"ctrl+k", HotkeyApple, "ctrl+k"},
		{"alt+shift+enter", HotkeyOther, "alt+shift+enter"},
		{"mod+1", HotkeyOther, "mod+1"},
	} {
		mods, key, ok := HotkeyBinding(tc.keys, tc.platform)
		if !ok {
			t.Errorf("HotkeyBinding(%q) 未识别", tc.keys)
			continue
		}
		got, ok := FormatHotkey(mods, key, tc.platform)
		if !ok || got != tc.want {
			t.Errorf("%q(%v) 往返得到 %q，期望 %q", tc.keys, tc.platform, got, tc.want)
		}
	}
}

// mod 是唯一按平台换身的修饰符：Apple 上是 ⌘，其余平台上是 Ctrl。
func TestHotkeyModFollowsPlatform(t *testing.T) {
	if mods, _, _ := HotkeyBinding("mod+k", HotkeyApple); mods&ui.Super == 0 {
		t.Error("Apple 平台的 mod 未解析成 Super")
	}
	if mods, _, _ := HotkeyBinding("mod+k", HotkeyOther); mods&ui.Ctrl == 0 {
		t.Error("非 Apple 平台的 mod 未解析成 Ctrl")
	}
}

// 纯修饰符没有可绑定的键，单独修饰键录制必须被判定为无效而不是写入空串。
func TestHotkeyNeedsPlainKey(t *testing.T) {
	for _, keys := range []string{"mod", "shift+ctrl", ""} {
		if _, _, ok := HotkeyBinding(keys, HotkeyOther); ok {
			t.Errorf("%q 只有修饰符，不该解析成功", keys)
		}
	}
}

// 未知键名必须显式失败，否则会被静默当成无键绑定。
func TestHotkeyRejectsUnknownKey(t *testing.T) {
	if _, _, ok := HotkeyBinding("mod+\u00a7", HotkeyOther); ok {
		t.Error("未知键 § 应返回 false")
	}
}

// "++" 是加号键而不是两个分隔符；这是 splitKeys 存在的理由。
func TestSplitKeysPlusIsAKey(t *testing.T) {
	got := splitKeys("++")
	if len(got) != 1 || got[0] != "plus" {
		t.Errorf("splitKeys(\"++\") = %v，期望 [plus]", got)
	}
	if got := splitKeys(" mod + shift + k "); len(got) != 3 {
		t.Errorf("splitKeys 去空白后应得 3 段，实得 %v", got)
	}
}
