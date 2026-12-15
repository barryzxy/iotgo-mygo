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
	// 巡检断言挂在这个每测试都走的入口上，新写的测试不必记得单独调 quiet。
	quiet(t, tt)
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

// quiet 守住整包的巡检报告。带上类别再报，因为三类的修法不同：
// 裸读要接信号，恒目标要去掉包装，越界写要改宿主归属。
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, k := range []struct {
		what string
		got  []string
	}{
		{"裸读宿主", tt.Untracked()},
		{"恒定目标", tt.StaticEffects()},
		{"越界写", tt.OwnedWrites()},
	} {
		for _, at := range k.got {
			if strings.Contains(at, "iotgo-mygo/navigation/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}
