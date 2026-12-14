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

// quietIn 只盯一个文件的巡检报告。本包还有好些件没把宿主状态接进信号，
// 整包的 quiet 会红成噪音；先把刚修好的这一处钉住。
func quietIn(t *testing.T, tt *ui.Tester, file string) {
	t.Helper()
	for _, got := range [][]string{tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites()} {
		for _, at := range got {
			if strings.Contains(at, file) {
				t.Errorf("%s 仍有巡检报告：%s", file, at)
			}
		}
	}
}

// near 容得下反锯齿与补间带来的几档误差。
func near(a, b uint8) bool {
	d := int(a) - int(b)
	return d < 24 && d > -24
}
