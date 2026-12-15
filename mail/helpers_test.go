package mail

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
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(view) }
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

func testMail() Mail {
	return Mail{ID: "m1", Sender: "Ana", Subject: "Release", Preview: "Notes", Body: "Ready", Time: "10:00", Unread: true}
}

// quiet 断言本包的三类巡检报告为空：绘图读数里裸读宿主值（Untracked）、给一个
// 恒定的目标套层补间（StaticEffects，建好即终值，每帧白造一个 Animated）、以及往
// 别的信号名下写（OwnedWrites）。三者都会让画面停在首轮算出的值。
// 站点只按路径筛本库的 mail/，因为 Tester 报的是编译期的绝对路径。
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
			if strings.Contains(at, "iotgo-mygo/mail/") {
				t.Errorf("巡检仍有报告（%s）：%s", k.what, at)
			}
		}
	}
}
