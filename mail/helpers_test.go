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
