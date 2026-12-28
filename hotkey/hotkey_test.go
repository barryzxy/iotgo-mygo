package hotkey

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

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

// 键名表少一个名字，宿主把动作绑到那个键上就静默失灵：Binding 解析不出来，派发
// 不听、键帽也不画，界面上看不出任何原因。insert 与这几个标点是快捷键录制器会给的，
// 一并认得，名字也拼得回来。
func TestBindingKnowsThePunctuationKeys(t *testing.T) {
	for _, one := range []struct{ keys, shown string }{
		{"insert", "Ins"},
		{"mod+quote", "Ctrl+'"},
		{"mod+backquote", "Ctrl+`"},
		{"mod+bracketleft", "Ctrl+["},
		{"mod+bracketright", "Ctrl+]"},
		{"mod+backslash", `Ctrl+\`},
	} {
		mods, key, ok := Binding(one.keys, Other)
		if !ok || key == 0 {
			t.Errorf("%q 解析不出键", one.keys)
			continue
		}
		if got := Plain(one.keys, Other); got != one.shown {
			t.Errorf("%q 画成 %q，想要 %q", one.keys, got, one.shown)
		}
		// 录制器记下按下的键时走的是 Format，两个方向得说同一个名字。
		back, ok := Format(mods, key, Other)
		if !ok || back != one.keys {
			t.Errorf("Format 该拼回 %q，实得 %q (%t)", one.keys, back, ok)
		}
	}
}

// 录入件在等主键的那一会儿要把已经按住的修饰键画成键帽。Mods 必须与 Format 拼出
// 同一份前缀，否则同一个组合在待键时与落定后会长成两个样子；一个键都没按住时它
// 得是空串，不能留下一条光秃秃的加号。
func TestModsMatchesFormatPrefix(t *testing.T) {
	for _, one := range []struct {
		mods ui.Modifiers
		want string
	}{
		{ui.Ctrl, "mod"},
		{ui.Ctrl | ui.Shift, "mod+shift"},
		{ui.Alt, "alt"},
		{ui.Super, "meta"},
		{0, ""},
	} {
		if got := Mods(one.mods, Other); got != one.want {
			t.Errorf("Mods(%v, Other) = %q，想要 %q", one.mods, got, one.want)
		}
		chord, ok := Format(one.mods, ui.KeyK, Other)
		if !ok {
			t.Errorf("Format(%v, K) 该认得", one.mods)
			continue
		}
		if pre := Mods(one.mods, Other); pre != "" && !strings.HasPrefix(chord, pre+"+") {
			t.Errorf("Format = %q，与待键时的前缀 %q 对不上", chord, pre)
		}
	}
}
