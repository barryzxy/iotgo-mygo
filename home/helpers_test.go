package home

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(style.Padding(10), style.Gap(8)).Children(view) }
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
	// 巡检断言挂在这个每测试都走的入口上，新写的测试不必记得单独调 quiet。
	quiet(t, tt)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

// baseline 用 Delete 填充 history，home 从不播放。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Delete)
	}
	return sound.Recent()
}

// heard 列出 baseline 以来播放过的 cue。
func heard(before []sound.Cue) []sound.Cue {
	after := sound.Recent()
	if len(before) != 32 || slices.Equal(before, after) {
		return nil
	}
	i := 0
	for i < len(after) && after[i] == sound.Delete {
		i++
	}
	return after[i:]
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	if got := heard(before); !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

func exact(tt *ui.Tester, s string) bool { return slices.Contains(tt.Texts(), s) }

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 600, 600, 1)
}

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	return r
}

// swapUnderPress 按下 name、重排并在该处释放。
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r := rectOf(t, tt, name)
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	reorder()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
}

func drag(tt *ui.Tester, from, to ui.Rect) {
	a := ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}
	b := ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2}
	tt.Press(a, 0)
	tt.MoveTo(b)
	tt.Release(b)
	tt.Frame()
}

// inside 在 r 离开 left..right 时失败。
func inside(t *testing.T, name string, r ui.Rect, left, right float32) {
	t.Helper()
	if r.W <= 0 || r.X < left-0.5 || r.X+r.W > right+0.5 {
		t.Errorf("%s spans %.1f..%.1f, outside %.1f..%.1f", name, r.X, r.X+r.W, left, right)
	}
}

// quiet 断言本包的三类巡检报告为空：绘图读数里裸读宿主值（Untracked）、给一个
// 恒定的目标套层补间（StaticEffects，建好即终值，每帧白造一个 Animated）、以及往
// 别的信号名下写（OwnedWrites）。三者都会让画面停在首轮算出的值。
// 站点只按路径筛本库的 home/，因为 Tester 报的是编译期的绝对路径。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	// 带上类别再报，因为三类的修法不同：裸读要接信号，恒目标要摘包装。
	for _, k := range []struct {
		what string
		got  []string
	}{
		{"裸读宿主", tt.Untracked()},
		{"恒定目标", tt.StaticEffects()},
		{"越界写", tt.OwnedWrites()},
	} {
		for _, at := range k.got {
			if strings.Contains(at, "iotgo-mygo/home/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}

// near 容得下反锯齿与补间带来的几档误差。
func near(a, b uint8) bool {
	d := int(a) - int(b)
	return d < 24 && d > -24
}
