package overlay

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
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

// quietView 把整扇窗过一遍巡检：绑定外的裸读、跑一轮就再不跑的效应、在装配体里写
// 别人的信号，任一有一笔就算测试红。本包的件里已有个 quiet(label)，故换个名字。
func quietView(t *testing.T, tt *ui.Tester) {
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

// newView 建测试窗口，并在测试收尾时替它交一份巡检。守卫做在建窗这一步，
// 是因为逐条测试手写 quiet 很容易漏，一漏那扇窗就没人看了。
func newView(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, view, w, h)
	t.Cleanup(func() { quietView(t, tt) })
	return tt
}

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.FrameRequested() && !tt.Animating() {
		return
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s still moving", what)
	}
}

// baseline 把 Recent 填成 Notify，而本包的浮层从不播它。
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Notify)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Notify {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
