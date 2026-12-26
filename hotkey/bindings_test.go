package hotkey

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 生效键串取覆盖值，显式清空的键位不能被出厂值盖回来。
func TestBindingsKeysOfPrefersOverride(t *testing.T) {
	b := NewBindings(Action{ID: "save", Default: "mod+s"}, Action{ID: "quit", Default: "mod+q"})
	if got := b.KeysOf("save"); got != "mod+s" {
		t.Fatalf("默认键应是 mod+s，实得 %q", got)
	}
	if !b.SetKeys("save", "mod+shift+s") || b.KeysOf("save") != "mod+shift+s" {
		t.Fatal("录制的新键没写进去")
	}
	b.RestoreDefault("save")
	if got := b.KeysOf("save"); got != "mod+s" {
		t.Fatalf("撤掉覆盖后应回到 mod+s，实得 %q", got)
	}
	if !b.SetKeys("save", "") || b.KeysOf("save") != "" {
		t.Fatal("清空是显式解绑，不该被默认值复活")
	}
	if b.KeysOf("nope") != "" || b.SetKeys("nope", "mod+z") {
		t.Fatal("表里没有的 ID 应拒绝写入")
	}
	b.ApplyOverrides(map[string]string{"quit": "mod+x", "gone": "mod+y"})
	if got := b.KeysOf("quit"); got != "mod+x" {
		t.Fatalf("读回的键位没生效，实得 %q", got)
	}
	if _, ok := b.Overrides()["gone"]; ok {
		t.Fatal("已删动作的旧键位应被丢掉")
	}
}

// 同组键的另一种写法与解析不出的串都必须拒收，否则两处抢一个键、界面无报错。
func TestBindingsSetKeysRejectsClashAndGarbage(t *testing.T) {
	b := NewBindings(Action{ID: "a", Default: "mod+k"}, Action{ID: "b", Default: "mod+j"})
	if b.SetKeys("b", "k+mod") {
		t.Fatal("与 a 同组键的倒序写法该判冲突")
	}
	if b.SetKeys("b", "banana") {
		t.Fatal("解析不出键的串该拒绝")
	}
	if !b.SetKeys("b", "shift+mod+k") {
		t.Fatal("多按一个 shift 是新键，不该被拦")
	}
	if got := b.Conflicts("a", "shift+mod+k"); len(got) != 1 || got[0] != "b" {
		t.Fatalf("冲突表应指认 b，实得 %v", got)
	}
}

// 一次按下只跑一次：开关类动作吃了自动重复就会按住抖。
func TestBindingsDispatchIgnoresAutoRepeat(t *testing.T) {
	t.Skip("1.0 Tester 无 KeyRepeat，重复键需 ui 包内 platform 事件；守卫逻辑见 bindings.go")
	toggles, steps := 0, 0
	b := NewBindings(
		Action{ID: "toggle", Default: "f3", Run: func() { toggles++ }},
		Action{ID: "step", Default: "f4", Repeat: true, Run: func() { steps++ }},
	)
	tt := uitest.Open(t, func() { b.Dispatch() }, 300, 200)
	tt.Frame()
	tt.Key(0, ui.KeyF3)
	tt.Frame()
	tt.Key(0, ui.KeyF3)
	tt.Frame()
	if toggles != 1 {
		t.Errorf("按住 f3 时开关跑了 %d 次，期望 1", toggles)
	}
	tt.Key(0, ui.KeyF4)
	tt.Frame()
	tt.Key(0, ui.KeyF4)
	tt.Frame()
	if steps != 2 {
		t.Errorf("步进动作跑了 %d 次，期望连重复也算", steps)
	}
}

// 裸键在焦点吃文本时让路，带修饰的组合键不受影响：打字打出「新建」是最难查的误触。
func TestBindingsBareKeyYieldsToText(t *testing.T) {
	bared, chorded := 0, 0
	b := NewBindings(
		Action{ID: "new", Default: "n", Run: func() { bared++ }},
		Action{ID: "newwin", Default: "mod+n", Run: func() { chorded++ }},
	)
	text := ui.NewSignal("")
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(text).AutoFocus()
			b.Dispatch()
		})
	}, 300, 200)
	tt.Frame()
	tt.Type("n")
	if bared != 0 || chorded != 0 || text.Get() != "n" {
		t.Fatalf("输入框里打 n 跑了裸键 %d 次、组合键 %d 次，框里是 %q", bared, chorded, text.Get())
	}
	// 否则 Ctrl+N 在字段里就点不动了；mod 按当前平台展开，别硬写 Ctrl。
	mods, key, _ := Binding("mod+n", Auto)
	tt.Key(mods, key)
	tt.Frame()
	if chorded != 1 || bared != 0 {
		t.Fatalf("组合键在输入框里也应应答，实跑裸键 %d 次、组合键 %d 次", bared, chorded)
	}
}

// 让路只针对会动到字段的键：焦点在输入框里时 F1 仍该应答，否则左栏一排输入框
// 能让整个窗口的功能键失灵，而界面上看不出任何原因。
func TestBindingsFunctionKeysAnswerWhileTyping(t *testing.T) {
	hits, letters := 0, 0
	b := NewBindings(
		Action{ID: "help", Default: "f1", Run: func() { hits++ }},
		Action{ID: "new", Default: "n", Run: func() { letters++ }},
	)
	text := ui.NewSignal("")
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(text).AutoFocus()
			b.Dispatch()
		})
	}, 300, 200)
	tt.Frame()
	tt.Key(0, ui.KeyF1)
	if hits != 1 {
		t.Fatalf("焦点在输入框时 F1 跑了 %d 次，功能键不该让路", hits)
	}
	tt.Type("n")
	if letters != 0 || text.Get() != "n" {
		t.Fatalf("打字母该进框而不是触发裸键，跑了 %d 次、框里是 %q", letters, text.Get())
	}
}

// Enabled 为假时动作既不听键，也不该在清单里显示成可用——这里只守住前者。
func TestBindingsDispatchSkipsDisabled(t *testing.T) {
	runs := 0
	on := ui.NewSignal(false)
	b := NewBindings(Action{ID: "x", Default: "f7", Enabled: func() bool { return on.Get() }, Run: func() { runs++ }})
	tt := uitest.Open(t, func() { b.Dispatch() }, 300, 200)
	tt.Frame()
	tt.Key(0, ui.KeyF7)
	if runs != 0 {
		t.Fatalf("禁用时跑了 %d 次", runs)
	}
	on.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyF7)
	if runs != 1 {
		t.Fatalf("放开后应立刻听键，实跑 %d 次", runs)
	}
}

// 悬浮揭示只读当前修饰键，不存状态：输入框吃文本时即便按住也不该浮出来。
func TestRevealedFollowsHeldModifiers(t *testing.T) {
	t.Cleanup(func() { SetRevealMods(ui.Alt) })
	SetRevealMods(ui.Alt)
	blank := ui.NewSignal("")
	var idle, typing bool
	ttIdle := uitest.Open(t, func() {
		ui.Text("idle").Style(s.Dynamic(func() s.Attr {
			idle = Revealed()
			return s.Attr{}
		}))
	}, 300, 200)
	ttType := uitest.Open(t, func() {
		ui.Column().Children(func() {
			ui.TextInput(blank).AutoFocus()
		})
		ui.Text("").Style(s.Dynamic(func() s.Attr {
			typing = Revealed()
			return s.Attr{}
		}))
	}, 300, 200)
	hold := func(m ui.Modifiers) {
		ttIdle.HoldModifiers(m)
		ttType.HoldModifiers(m)
		ttIdle.Frame()
		ttType.Frame()
	}
	hold(0)
	if idle || typing {
		t.Fatal("没按住揭示键时不该处于揭示态")
	}
	hold(ui.Alt)
	if !idle {
		t.Fatal("按住揭示键应进入揭示态")
	}
	if typing {
		t.Fatal("焦点在输入框时不该揭示，否则键帽会盖住用户正在打的字")
	}
	SetRevealMods(0)
	hold(0)
	hold(ui.Alt)
	if idle || typing {
		t.Fatal("关掉揭示键后不该再亮起")
	}
}

// 改过键位之后旧键必须当场失效：注册换新全靠 Dispatch 里那条跟随版本号的读，
// 装配期直接读只会读一次，旧注册就挂到别处碰巧重建为止。
func TestBindingsDispatchReRegistersOnKeyChange(t *testing.T) {
	runs := 0
	b := NewBindings(Action{ID: "save", Default: "f3", Run: func() { runs++ }})
	tt := uitest.Open(t, func() { b.Dispatch() }, 300, 200)
	tt.Frame()
	tt.Key(0, ui.KeyF3)
	tt.Frame()
	if runs != 1 {
		t.Fatalf("出厂键应跑一次，实得 %d", runs)
	}
	b.SetKeys("save", "f5")
	tt.Frame()
	tt.Key(0, ui.KeyF3)
	tt.Frame()
	if runs != 1 {
		t.Fatalf("改了键之后旧键不该再跑，实得 %d", runs)
	}
	tt.Key(0, ui.KeyF5)
	tt.Frame()
	if runs != 2 {
		t.Fatalf("新键应跑一次，实得 %d", runs)
	}
}
