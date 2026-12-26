package typography

import (
	"image"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

// appears 建一个测试器，把件放进「先有布局好的父容器，再让它出现」的两轮装配里。
//
// 1.0 的 s.Enter 只在父元素上一帧已经布局过时才播（docs ui/transitions.md 写明：
// 一次性打开的页面或对话框不会让每个后代都入场），所以把件直接写进测试窗的
// 视图里，入场动画根本不会开始，settles 的「动画起来了」就成假失败。让件真的
// 「出现」，测的仍是老那两件事：会动，而且动得完。
//
// 除了开头多一个 t，参数顺序跟 uitest.Open 一致，好让用例只换个名字。
func appears(t *testing.T, view func(), w, h float32) *ui.Tester {
	show := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Grow(1)).Children(func() { ui.Show(show, view) })
	}, w, h)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	return tt
}

// rests 断言「这一屏是安静的」：没有过渡在跑，也没有谁在索要下一帧。
//
// 1.0 把入场限定在「父元素上一帧已经布局过」的件上，整列一次建好的列表因此不会
// 逐行入场（mygo 在 ui/transition_list_test.go 里把这条钉成了断言，第一帧就在动的
// 列表算失败）。这类件要测的就不是「进场了没」，而是「别留下停不下来的动画」。
func rests(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Errorf("%s: keeps asking for frames on the first screen", what)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Errorf("%s: animation never settled", what)
	}
}

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	// 1.0 把「下一帧还排着吗」从 FramePending 改叫 FrameRequested，问的是同一件事：
	// 有没有东西在索要帧。动画没起来与动画不停，在这里分别是两种失败。
	if !tt.FrameRequested() {
		t.Errorf("%s: no animation", what)
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s: animation never settled", what)
	}
}

func count(cue sound.Cue) int {
	n := 0
	for _, c := range sound.Recent() {
		if c == cue {
			n++
		}
	}
	return n
}

// fresh 在空记录上取基线：只保留最近 32 条，历史满了以后新按下的一条会把
// 最旧的一条挤掉，差值看起来就成了 0，像是根本没响。
func fresh(cue sound.Cue) int {
	sound.ResetRecent()
	return count(cue)
}

// quiet 是 1.0 UI 测试的常设关卡：没有 watcher 的读、再也跑不到第二次的
// effect、写不属于自己信号，都要在这里拦下。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("writes to signals not owned: %v", got)
	}
}

func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	fn()
}

func near(img *image.RGBA, x, y int, want style.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

// drift 量一个像素离某个颜色有多远（三个通道的绝对差相加）。
//
// 淡入类件不能用 near 判「还没变」：1.0 的关键帧在第一帧就走掉了一大截（实测 160ms
// 的淡入首帧已到 0.27），像素早已离开背景几档，只是远未到末值。要看的是「离背景更远了
// 没有」，那就得拿到距离本身，而不是它是否落在某个容差内。
func drift(img *image.RGBA, x, y int, want style.Color) int {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return d(p.R, want.R) + d(p.G, want.G) + d(p.B, want.B)
}

func textCount(tt *ui.Tester, want string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == want {
			n++
		}
	}
	return n
}
