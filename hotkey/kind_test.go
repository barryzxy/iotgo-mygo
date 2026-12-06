package hotkey

import "testing"

// 分档只看有没有修饰键，它决定键帽画在控件脸里还是画在悬浮层上。
func TestKindShapes(t *testing.T) {
	for _, tc := range []struct {
		keys string
		want Shape
	}{
		{"", ShapeNone}, {"banana", ShapeNone}, {"shift", ShapeNone},
		{"f1", ShapeBare}, {"n", ShapeBare}, {"slash", ShapeBare}, {"9", ShapeBare},
		{"mod+k", ShapeChord}, {"shift+f1", ShapeChord}, {"alt+ctrl+delete", ShapeChord},
	} {
		if got := Kind(tc.keys); got != tc.want {
			t.Errorf("Kind(%q) = %v，期望 %v", tc.keys, got, tc.want)
		}
	}
}

// 纯文本行给 tooltip 用，所以它得认得符号平台的书写次序。
func TestPlainOtherPlatform(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"mod+shift+k", "Ctrl+Shift+K"}, {"up", "↑"}, {"escape", "Esc"},
		{"mod+1", "Ctrl+1"}, {"", ""}, {"k+shift+mod", "Ctrl+Shift+K"},
	} {
		if got := Plain(tc.keys, Other); got != tc.want {
			t.Errorf("Plain(%q, Other) = %q，期望 %q", tc.keys, got, tc.want)
		}
	}
}

// 键串由作者随手写，Apple 上必须按 ⌃⌥⇧⌘ 重排，普通键留在最后。
func TestPlainAppleOrder(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"k+shift+mod", "⇧⌘K"}, {"mod+k", "⌘K"}, {"alt+ctrl+delete", "⌃⌥Del"},
	} {
		if got := Plain(tc.keys, Apple); got != tc.want {
			t.Errorf("Plain(%q, Apple) = %q，期望 %q", tc.keys, got, tc.want)
		}
	}
}
