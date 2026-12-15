package finance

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

// park rests the pointer away from the cards before a host write is measured.
func park(tt *ui.Tester) {
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(2 * time.Second)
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

func testTransaction() Transaction {
	return Transaction{Merchant: "Bookstore", Category: "Books", Amount: -24}
}

func testLevels() []BookLevel {
	return []BookLevel{{Price: 99, Amount: 2}, {Price: 98, Amount: 4}}
}

func testAsks() []BookLevel {
	return []BookLevel{{Price: 101, Amount: 3}, {Price: 102, Amount: 1}}
}

func panics(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	fn()
}
