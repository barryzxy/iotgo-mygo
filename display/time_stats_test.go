package display

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestLocale(t *testing.T) {
	label := ui.NewSignal("EN")
	tt := ui.NewTester(func() { Locale(label.Get) }, 300, 200)
	label.Set("中文")
	tt.Frame()
	settles(t, tt, "Locale")
	find(t, tt, "中文")
}

func TestPresence(t *testing.T) {
	status := ui.NewSignal(PresenceOffline)
	label := ui.NewSignal("Offline")
	tt := ui.NewTester(func() { Presence(status.Get, label.Get) }, 300, 200)
	status.Set(PresenceOnline)
	label.Set("Online")
	tt.Frame()
	settles(t, tt, "Presence")
	if !tt.HasText("Online") || tt.HasText("Offline") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestOrSeparator(t *testing.T) {
	tt := ui.NewTester(func() { OrSeparator("OR") }, 300, 200)
	settles(t, tt, "OrSeparator")
	find(t, tt, "OR")
}

func TestWatermark(t *testing.T) {
	tt := ui.NewTester(func() {
		Watermark("DRAFT", func() { ui.Box().Style(s.Width(180), s.Height(90)) })
	}, 300, 200)
	settles(t, tt, "Watermark")
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("DRAFT") {
		t.Error("watermark text missing")
	}
}

func TestAccentCard(t *testing.T) {
	tt := ui.NewTester(func() { AccentCard(func() { ui.Text("Body") }) }, 300, 200)
	settles(t, tt, "AccentCard")
	find(t, tt, "Body")
}

func TestComparison(t *testing.T) {
	before := ui.NewSignal(10.0)
	after := ui.NewSignal(12.0)
	tt := ui.NewTester(func() { Comparison(before.Get, after.Get) }, 300, 200)
	after.Set(14)
	tt.Frame()
	settles(t, tt, "Comparison")
	find(t, tt, "14")
}

func TestScore(t *testing.T) {
	value := ui.NewSignal(42.0)
	tt := ui.NewTester(func() { Score(value.Get, ScoreOptions{}) }, 300, 200)
	value.Set(84)
	tt.Frame()
	settles(t, tt, "Score ring")
	find(t, tt, "84")
	panics(t, "Score value", func() { ui.Render(func() { Score(func() float64 { return 101 }, ScoreOptions{}) }, 10, 10, 1) })
}

func TestLevel(t *testing.T) {
	progress := 0.25
	progressSig := ui.NewSignal(progress)
	tt := ui.NewTester(func() { Level(2, progressSig.Get, LevelOptions{Label: "Stage"}) }, 300, 200)
	progressSig.Set(0.75)
	tt.Frame()
	settles(t, tt, "Level fill")
	find(t, tt, "Stage 2")
	panics(t, "Level progress", func() { ui.Render(func() { Level(2, func() float64 { return 2 }, LevelOptions{}) }, 10, 10, 1) })
}

func TestStreak(t *testing.T) {
	days := ui.NewSignal(4)
	tt := ui.NewTester(func() { Streak(days.Get) }, 300, 200)
	days.Set(5)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	find(t, tt, "5")
	panics(t, "Streak days", func() { ui.Render(func() { Streak(func() int { return -1 }) }, 10, 10, 1) })
}

func TestAchievement(t *testing.T) {
	unlocked := ui.NewSignal(false)
	tt := ui.NewTester(func() { Achievement("First ship", "trophy", unlocked.Get) }, 300, 200)
	unlocked.Set(true)
	tt.Frame()
	settles(t, tt, "Achievement shine")
	find(t, tt, "First ship")
	panics(t, "Achievement name", func() { ui.Render(func() { Achievement("", "trophy", func() bool { return false }) }, 10, 10, 1) })
}

func TestCounter(t *testing.T) {
	target := ui.NewSignal(100)
	tt := ui.NewTester(func() { Counter(target.Get) }, 300, 200)
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("0") || tt.HasText("100") {
		t.Fatalf("counter did not count: %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	find(t, tt, "100")
	target.Set(200)
	tt.Frame()
	settles(t, tt, "Counter target")
	find(t, tt, "200")
}

func TestLiveClock(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	tt := ui.NewTesterWith(func() { LiveClock() }, 300, 200, ui.TesterOptions{Now: start})
	expected := func(at time.Time) string {
		return i18n.FormatDate("en", at, i18n.DateOptions{Time: i18n.MediumStyle})
	}
	find(t, tt, expected(start))
	tt.Advance(time.Second)
	find(t, tt, expected(start.Add(time.Second)))
}

func TestCountdownTo(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	target := start.Add(65 * time.Second)
	tt := ui.NewTesterWith(func() { CountdownTo(target) }, 400, 200, ui.TesterOptions{Now: start})
	tt.Frame()
	if !tt.HasText("0d 00h 01m 05s") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("0d 00h 01m 03s") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWeather(t *testing.T) {
	condition := ui.NewSignal(WeatherSunny)
	temperature := ui.NewSignal(22.5)
	tt := ui.NewTester(func() { Weather(condition.Get, temperature.Get, "°C") }, 300, 200)
	condition.Set(WeatherRainy)
	temperature.Set(18)
	tt.Frame()
	settles(t, tt, "Weather")
	find(t, tt, "18°C")
	panics(t, "Weather condition", func() {
		ui.Render(func() {
			Weather(func() WeatherCondition { return WeatherCondition(9) }, func() float64 { return 20 }, "°C")
		}, 10, 10, 1)
	})
}

func TestIDCard(t *testing.T) {
	fields := []KeyValuePair{{Key: "Role", Value: "Engineer"}, {Key: "Team", Value: "Interface"}}
	tt := ui.NewTester(func() { IDCard("Ada Lovelace", nil, fields) }, 500, 300)
	settles(t, tt, "IDCard")
	find(t, tt, "Ada Lovelace")
	find(t, tt, "Engineer")
	panics(t, "IDCard fields", func() { ui.Render(func() { IDCard("Ada", nil, nil) }, 10, 10, 1) })
}

func TestCountdownFormatsDays(t *testing.T) {
	tt := ui.NewTester(func() { c := ui.Current(); CountdownTo(c.Now().Add(49 * time.Hour)) }, 400, 200)
	tt.Frame()
	if !tt.HasText("2d 01h 00m 00s") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMetricRejectsNaN(t *testing.T) {
	panics(t, "Metric NaN", func() {
		ui.Render(func() { Metric(func() float64 { return math.NaN() }, "ms") }, 10, 10, 1)
	})
}
