package chart

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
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

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatalf("click %q: %v", s, err)
	}
	tt.Frame()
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

func render(view func()) { ui.Render(view, 500, 400, 1) }

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s still moving", what)
	}
	// 巡检断言挂在这个每测试都走的入口上，新写的测试不必记得单独调 quiet。
	quiet(t, tt)
}

// baseline 用 Error 填充 Recent，chart 不会播放它。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Error)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Error {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

// near 容得下反锯齿带来的几档误差。走整数相减：uint8 的 a-b 会回绕，
// 用 || 拼起来就等于任何两个颜色都“近似”，整片扫描白扫。
func near(a, b uint8) bool {
	d := int(a) - int(b)
	return d < 24 && d > -24
}

// inked 统计 r 内接近 k 的像素数。
func inked(tt *ui.Tester, r ui.Rect, k style.Color) int {
	img := tt.Image()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
				n++
			}
		}
	}
	return n
}

// quiet 断言本包的三类巡检报告为空：绘图读数里裸读宿主值（Untracked）、给一个
// 恒定的目标套层补间（StaticEffects，建好即终值，每帧白造一个 Animated）、以及往
// 别的信号名下写（OwnedWrites）。三者都会让画面停在首轮算出的值。
// 站点只按路径筛本库的 chart/，因为 Tester 报的是编译期的绝对路径。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, got := range [][]string{tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites()} {
		for _, at := range got {
			if strings.Contains(at, "iotgo-mygo/chart/") {
				t.Errorf("巡检仍有报告：%s", at)
			}
		}
	}
}
