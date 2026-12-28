package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// 按下组合键就把键串落进宿主的指针。断言写 "mod+k" 而不是 "Ctrl+k"：Cmd 在非 Apple
// 平台就是 Ctrl、在 Apple 上是 ⌘，hotkey.Format 两头都拼成 mod。
func TestShortcutInputRecordsChord(t *testing.T) {
	keys := ""
	tt := ui.NewTester(func() {
		ShortcutInput("Editor shortcut", &keys, ShortcutInputOptions{})
	}, 400, 200)
	before := baseline()
	if err := tt.Click("Editor shortcut"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "ShortcutInput recording")
	tt.Key(ui.Cmd, ui.KeyK)
	settles(t, tt, "ShortcutInput chord")
	if keys != "mod+k" {
		t.Errorf("keys = %q，想要 mod+k", keys)
	}
	if !appended(before, sound.Open, sound.Success) {
		t.Errorf("提示音不对：%v", sound.Recent())
	}
	quiet(t, tt)
}

// 裸键默认录不进去：只出提示、不动值，因为按 hotkey.EditsField 的口径它多半会动到
// 正在打字的字段。宿主明确 AllowBare 才落值。
func TestShortcutInputBareKeyNeedsOptIn(t *testing.T) {
	strict, open := "", ""
	tt := ui.NewTester(func() {
		ShortcutInput("Bare", &strict, ShortcutInputOptions{})
		ShortcutInput("Allowed", &open, ShortcutInputOptions{AllowBare: true})
	}, 400, 200)
	if err := tt.Click("Bare"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF1)
	if strict != "" || !tt.HasText("Hold Ctrl, Alt or Shift") {
		t.Errorf("strict = %q，texts %q", strict, tt.Texts())
	}
	if err := tt.Click("Allowed"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF1)
	if open != "f1" {
		t.Errorf("AllowBare 下 open = %q，想要 f1", open)
	}
}

// Escape 只是退出录入：录到一半不落地，所以原来那串键帽还在，宿主的值也没动。
func TestShortcutInputEscapeRestores(t *testing.T) {
	keys := "mod+shift+k"
	tt := ui.NewTester(func() {
		ShortcutInput("Save", &keys, ShortcutInputOptions{})
	}, 400, 200)
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "ShortcutInput open")
	tt.Key(0, ui.KeyEscape)
	settles(t, tt, "ShortcutInput escape")
	if keys != "mod+shift+k" {
		t.Errorf("keys = %q，想要留下 mod+shift+k", keys)
	}
	if !tt.HasExactText("Ctrl") {
		t.Errorf("原键串没画回来：%q", tt.Texts())
	}
}

// 橡皮擦清的是当前绑定：按名字点它，宿主的指针就空了。
func TestShortcutInputEraserClears(t *testing.T) {
	keys := "mod+b"
	tt := ui.NewTester(func() {
		ShortcutInput("Bookmark", &keys, ShortcutInputOptions{})
	}, 400, 200)
	tt.MoveTo(ui.Point{X: 200, Y: 40})
	settles(t, tt, "ShortcutInput hover")
	if err := tt.Click("Clear shortcut"); err != nil {
		t.Fatal(err)
	}
	if keys != "" {
		t.Errorf("keys = %q，橡皮擦没清空", keys)
	}
}
