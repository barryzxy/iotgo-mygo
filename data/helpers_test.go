package data

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// quiet 守住整包的巡检报告。带上类别再报，因为三类的修法不同：
// 裸读要接信号，恒目标要去掉包装，越界写要改到处理器或 Watch 的 apply。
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
			if strings.Contains(at, "iotgo-mygo/data/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}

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
	if tt.FrameRequested() {
		t.Errorf("%s still moving", what)
	}
	// 巡检断言挂在这个每测试都走的入口上，新写的测试不必记得单独调 quiet。
	quiet(t, tt)
}

// hush 先确认画面已经静止：还在补间的帧会把「外写有没有跟上」混进别的动画里。
// 静止才是这一笔的对照组，所以把当下的像素交给调用方再比一次。
func hush(t *testing.T, tt *ui.Tester, label string) []byte {
	t.Helper()
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(200 * time.Millisecond)
	if !bytes.Equal(a, tt.Image().Pix) {
		t.Fatalf("%s: picture still moving before the host write", label)
	}
	return a
}

// moved 报告宿主外写后画面真的换了：镜像缺「宿主->信号」那一头时，
// 读数停在装配那一刻，像素纹丝不动。
func moved(t *testing.T, tt *ui.Tester, a []byte, label string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if bytes.Equal(a, tt.Image().Pix) {
		t.Errorf("%s: picture did not follow the host write", label)
	}
}

// baseline 用 Error 填充 Recent，data 不会播放它。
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
