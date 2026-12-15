package project

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() { view() }) }
}

// testerNow 是 ui.NewTester 起步所用的那只时钟。视图里用 c.Now() 算日子的地方
// 拿到的都是它，测试若拿墙上的 time.Now() 造日期，两边差了几千天。
func testerNow() time.Time { return time.Unix(1_000_000, 0) }

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
	// 1.0 没有 FramePending：待办的帧要么是被请求的，要么是还在动的动画。
	if tt.FrameRequested() || tt.Animating() {
		t.Error("animation did not settle")
	}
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

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

// park 把指针挪到角落再走两秒：断宿主外写之前先这么一下，免得 hover 与
// 补间还在动就把账算下去。
func park(tt *ui.Tester) {
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(2 * time.Second)
}

func testTask() Task {
	return Task{ID: "T-1", Title: "Ship UI", Assignee: "Ana", Due: "Friday", Labels: []string{"UI"}}
}

// quiet 断言本包的三类巡检报告为空：绘图读数里裸读宿主值（Untracked）、给一个
// 恒定的目标套层补间（StaticEffects，建好即终值，每帧白造一个 Animated）、以及往
// 别的信号名下写（OwnedWrites）。三者都会让画面停在首轮算出的值。
// 站点只按路径筛本库的 project/，因为 Tester 报的是编译期的绝对路径。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	// 带上类别再报，因为三类的修法不同：裸读要接信号，恒目标要去掉包装。
	for _, k := range []struct {
		what string
		got  []string
	}{
		{"裸读宿主", tt.Untracked()},
		{"恒定目标", tt.StaticEffects()},
		{"越界写", tt.OwnedWrites()},
	} {
		for _, at := range k.got {
			if strings.Contains(at, "iotgo-mygo/project/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}
