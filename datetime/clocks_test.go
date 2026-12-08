package datetime

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

func TestAnalogClockSweeps(t *testing.T) {
	tt := ui.NewTester(func() { AnalogClock(AnalogClockOptions{}) }, 200, 200)
	// Tester 的钟只有 Advance 与 Frame 会动：每走一步记下自己的时刻，
	// 才停得准「下一格整秒前 50ms」——Advance 末了总画一帧，再添一格 refresh。
	now := clockStart()
	step := func(d time.Duration) {
		tt.Advance(d)
		now = now.Add(d + 16*time.Millisecond)
	}
	a := shot(tt)
	step(250 * time.Millisecond)
	if shot(tt) == a || !tt.FrameRequested() {
		t.Error("second hand did not sweep")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	now = now.Add(16 * time.Millisecond)
	b := shot(tt)
	step(time.Second - time.Duration(now.Nanosecond()) - 50*time.Millisecond)
	if shot(tt) != b {
		t.Error("hand moved within a second under reduced motion")
	}
	step(time.Second)
	if shot(tt) == b {
		t.Error("hand did not tick under reduced motion")
	}
	panics(t, "negative size", func() { render(func() { AnalogClock(AnalogClockOptions{Size: -1}) }) })
}

func TestDigitalClock(t *testing.T) {
	tt := ui.NewTester(func() { DigitalClock(DigitalClockOptions{Seconds: true}) }, 400, 100)
	first := tt.Texts()
	var frames []uint64
	for range 4 {
		tt.Advance(500 * time.Millisecond)
		frames = append(frames, shot(tt))
	}
	if frames[0] == frames[2] && frames[1] == frames[3] && frames[0] == frames[1] {
		t.Error("colon did not blink")
	}
	tt.Advance(time.Minute)
	if slices.Equal(tt.Texts(), first) {
		t.Errorf("digits stayed %q", first)
	}
}

func TestWorldClock(t *testing.T) {
	ahead := time.FixedZone("ahead", 0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		_, here := c.Now().Zone()
		ahead = time.FixedZone("ahead", here+3*3600)
		WorldClock([]Zone{{"Home", c.Now().Location()}, {"East", ahead}}, WorldClockOptions{})
	}, 400, 200)
	onMinute(tt)
	settles(t, tt, "WorldClock")
	find(t, tt, "Same time")
	find(t, tt, "3 h ahead")
	panics(t, "nil location", func() { render(func() { WorldClock([]Zone{{"X", nil}}, WorldClockOptions{}) }) })
}

func TestStopwatch(t *testing.T) {
	before := baseline()
	changes := 0
	tt := ui.NewTester(func() {
		Stopwatch(StopwatchOptions{}).OnChange(func() { changes++ })
	}, 400, 400)
	// 读数按引擎的钟走，而每次点击自己还要过一帧，所以这里不比死数字：
	// 总量与分段各有几十毫秒的帧钱，只比「两秒上下」和「一圈一秒半上下」。
	readouts := func() []time.Duration {
		var out []time.Duration
		for _, s := range tt.Texts() {
			var m, sec, cs int
			if n, err := fmt.Sscanf(s, "%02d:%02d.%02d", &m, &sec, &cs); n == 3 && err == nil {
				out = append(out, time.Duration(m)*time.Minute+time.Duration(sec)*time.Second+time.Duration(cs)*10*time.Millisecond)
			}
		}
		return out
	}
	near := func(d, want time.Duration) bool {
		return d >= want-50*time.Millisecond && d <= want+150*time.Millisecond
	}
	find(t, tt, "00:00.00")
	click(t, tt, "Start")
	tt.Advance(1500 * time.Millisecond)
	click(t, tt, "Lap 1")
	tt.Advance(500 * time.Millisecond)
	click(t, tt, "Stop")
	settles(t, tt, "Stopwatch")
	got := readouts()
	if len(got) != 2 {
		t.Fatalf("readouts %v in %q", got, tt.Texts())
	}
	total, lap := max(got[0], got[1]), min(got[0], got[1])
	if !near(total, 2*time.Second) || !near(lap, 1500*time.Millisecond) {
		t.Errorf("total %v, lap %v", total, lap)
	}
	click(t, tt, "Reset")
	settles(t, tt, "Stopwatch reset")
	if got := readouts(); len(got) != 1 || got[0] != 0 {
		t.Errorf("readouts after reset %v in %q", got, tt.Texts())
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	if changes != 4 {
		t.Errorf("%d changes, want 4", changes)
	}
}

func TestStopwatchWritesHundredths(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{{0, "00:00.00"}, {1500 * time.Millisecond, "00:01.50"},
		{2*time.Second + 90*time.Millisecond, "00:02.09"},
		{61*time.Minute + 5*time.Second + 40*time.Millisecond, "61:05.04"}} {
		if got := stopwatch(c.d); got != c.want {
			t.Errorf("stopwatch(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestCountdown(t *testing.T) {
	before := baseline()
	changes := 0
	tt := ui.NewTester(func() {
		Countdown(3*time.Second, CountdownOptions{}).OnChange(func() { changes++ })
	}, 400, 400)
	find(t, tt, "0:03")
	click(t, tt, "Start")
	tt.Advance(1200 * time.Millisecond)
	find(t, tt, "0:02")
	tt.Advance(2 * time.Second)
	settles(t, tt, "Countdown done")
	find(t, tt, "0:00")
	click(t, tt, "Reset")
	settles(t, tt, "Countdown reset")
	find(t, tt, "0:03")
	cues(t, before, sound.Tap, sound.Warning, sound.Tap)
	if changes != 3 {
		t.Errorf("%d changes, want 3", changes)
	}
	panics(t, "zero total", func() { render(func() { Countdown(0, CountdownOptions{}) }) })
}

func TestPomodoro(t *testing.T) {
	before := baseline()
	changes := 0
	tt := ui.NewTester(func() {
		Pomodoro(PomodoroOptions{Work: 2 * time.Second, Break: time.Second}).OnChange(func() { changes++ })
	}, 400, 400)
	find(t, tt, "Focus")
	click(t, tt, "Start")
	tt.Advance(2100 * time.Millisecond)
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "Break")
	tt.Advance(time.Second)
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "Focus")
	cues(t, before, sound.Tap, sound.Notify, sound.Notify)
	if changes != 3 {
		t.Errorf("%d changes, want 3", changes)
	}
}

func TestDigitalClockFollowsTheHourCycle(t *testing.T) {
	var am, pm, written string
	tt := ui.NewTester(func() {
		c := ui.Current()
		am, pm = i18n.DayPeriods(locale(), i18n.Abbreviated)
		written = i18n.FormatDate(locale(), c.Now(), i18n.DateOptions{Skeleton: "jm"})
		DigitalClock(DigitalClockOptions{})
	}, 400, 100)
	tt.SetLocale("en-US")
	tt.Frame()
	formats := strings.Contains(written, am) || strings.Contains(written, pm)
	if !formats {
		t.Fatalf("en-US wrote %q without a day period", written)
	}
	_, a := tt.Find(am)
	_, p := tt.Find(pm)
	shows := a || p
	if formats != shows {
		t.Errorf("MyGo writes %q; the clock shows a day period: %v", written, shows)
	}
}
