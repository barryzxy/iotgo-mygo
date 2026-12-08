package project

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() { view() }) }
}

// testerNow is the clock ui.NewTester starts on. 视图里用 c.Now() 算日子的地方
// 拿到的都是它，测试若拿墙上的 time.Now() 造日期，两边差了几千天。
func testerNow() time.Time { return time.Unix(1_000_000, 0) }

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
	// 1.0 没有 FramePending：待办的帧要么是被请求的，要么是还在动的动画。
	if tt.FrameRequested() || tt.Animating() {
		t.Error("animation did not settle")
	}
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

func testTask() Task {
	return Task{ID: "T-1", Title: "Ship UI", Assignee: "Ana", Due: "Friday", Labels: []string{"UI"}}
}
