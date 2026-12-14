package navigation

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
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

func render(view func()) { ui.Render(view, 400, 600, 1) }

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if tt.Animating() {
		t.Errorf("%s still moving", what)
	}
}

// baseline 用 Swipe 填满 Recent，navigation 从不播放。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Swipe {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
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
