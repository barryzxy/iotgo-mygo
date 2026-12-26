package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// 相对时间读的是时钟，所以测试把 Tester 的时钟钉在 base 上：用 time.Now() 起算的
// 将来那一档会差上不到一秒，取整就少一分钟，跑得快慢决定结果。
var clockBase = time.Unix(1700000000, 0)

func newClockView(t *testing.T, when time.Time, o RelativeTimeOptions) *ui.Tester {
	t.Helper()
	return uitest.OpenAt(t, clockBase, func() { RelativeTime(when, o) }, 300, 200)
}

func TestRelativeTime(t *testing.T) {
	when := clockBase.Add(-3 * time.Minute)
	tt := newClockView(t, when, RelativeTimeOptions{})
	find(t, tt, "3 min ago")
	tt.Advance(4 * time.Minute)
	find(t, tt, "7 min ago")
	custom := newClockView(t, when, RelativeTimeOptions{Minute: "分钟", AgoSuffix: " 前"})
	if !custom.HasText("分钟") {
		t.Errorf("custom units %q", custom.Texts())
	}
}

func TestRelativeTimeBoundaries(t *testing.T) {
	t.Run("future unit", func(t *testing.T) {
		when := clockBase.Add(65 * time.Minute)
		tt := newClockView(t, when, RelativeTimeOptions{})
		find(t, tt, "in 1 hr")
		// 越过 60 分钟那档就要换成分钟；多给一秒是因为测试器每帧推进 16ms，
		// 踩着 59 分钟的边界 Advance 会差一帧，测到的仍是换单位这一步。
		tt.Advance(5*time.Minute + time.Second)
		if !tt.HasText("in 59 min") {
			t.Errorf("texts %q", tt.Texts())
		}
	})
	t.Run("past unit", func(t *testing.T) {
		when := clockBase.Add(-61 * time.Minute)
		tt := newClockView(t, when, RelativeTimeOptions{})
		find(t, tt, "1 hr ago")
		tt.Advance(59*time.Minute + time.Second)
		if !tt.HasText("2 hr ago") {
			t.Errorf("texts %q", tt.Texts())
		}
	})
}

func TestTimestamp(t *testing.T) {
	// 1.0 的视图只装配一轮，所以「时间变了要重排」这一步必须把 when 做成信号，
	// 改普通变量到不了元素。
	when := ui.NewSignal(time.Date(2026, time.January, 5, 13, 7, 0, 0, time.UTC))
	tt := uitest.Open(t, func() { Timestamp(when) }, 500, 200)
	display := func() string {
		return i18n.FormatDate("en", when.Get(), i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	}
	find(t, tt, display())
	when.Set(when.Get().Add(24 * time.Hour))
	tt.Frame()
	settles(t, tt, "Timestamp")
	r := find(t, tt, display())
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	full := i18n.FormatDate("en", when.Get(), i18n.DateOptions{Date: i18n.FullStyle, Time: i18n.LongStyle})
	if !tt.HasText(full) {
		t.Errorf("tooltip %q, want %q", tt.Texts(), full)
	}
	quiet(t, tt)
}
