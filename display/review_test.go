package display

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var reviewStart = time.Unix(1_000_000, 0)

func TestWatermarkDoesNotBlockContent(t *testing.T) {
	clicks := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		Watermark("DRAFT", func() {
			ui.ButtonBase().Label("Inside").Style(s.Width(160), s.Height(80)).OnClick(func() {
				clicks.Set(clicks.Get() + 1)
			})
		})
	}, 300, 200)
	tt.ClickAt(ui.Point{X: 25, Y: 10})
	if clicks.Get() != 1 {
		t.Error("watermark blocked the content click")
	}
}

func TestLevelLeavesRoomDuringFill(t *testing.T) {
	progress := ui.NewSignal(0.75)
	var accent s.Color
	tt := ui.NewTester(func() {
		accent = s.Palette.Accent
		Level(2, progress.Get, LevelOptions{})
	}, 300, 200)
	tt.Frame()
	label := find(t, tt, "Level 2")
	probeX := 280
	probeY := int(label.Y + label.H + 6)
	progress.Set(1)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if near(tt.Image(), probeX, probeY, accent) {
		t.Error("remaining space disappeared before the fill arrived")
	}
	tt.Advance(2 * time.Second)
	if !near(tt.Image(), probeX, probeY, accent) {
		probeY = int(label.Y + label.H + 2)
		if !near(tt.Image(), probeX, probeY, accent) {
			t.Error("fill never completed")
		}
	}
}

func TestCounterKeepsLargeTargets(t *testing.T) {
	tt := ui.NewTester(func() { Counter(func() int { return 16777217 }) }, 400, 200)
	tt.Advance(2 * time.Second)
	if !tt.HasText("16777217") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCounterKeepsHugeTargets(t *testing.T) {
	tt := ui.NewTester(func() { Counter(func() int { return 9007199254740993 }) }, 500, 200)
	tt.Advance(2 * time.Second)
	if !tt.HasText("9007199254740993") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPriceRejectsNaNOldPrice(t *testing.T) {
	panics(t, "Price old NaN", func() {
		ui.Render(func() { Price(func() float64 { return 10 }, func() float64 { return math.NaN() }, "USD") }, 10, 10, 1)
	})
}

func TestLiveClockSecondBoundary(t *testing.T) {
	tt := ui.NewTesterWith(func() { LiveClock() }, 300, 200, ui.TesterOptions{Now: reviewStart})
	at := reviewStart
	shown := i18n.FormatDate("en", at, i18n.DateOptions{Time: i18n.MediumStyle})
	wait := time.Second - time.Duration(at.Nanosecond())
	tt.Advance(wait)
	next := i18n.FormatDate("en", at.Add(wait), i18n.DateOptions{Time: i18n.MediumStyle})
	if next == shown || !tt.HasText(next) {
		t.Errorf("clock stayed %q, want %q", shown, next)
	}
}

func TestCountdownTargetFraction(t *testing.T) {
	target := reviewStart.Add(60*time.Second + 250*time.Millisecond)
	tt := ui.NewTesterWith(func() { CountdownTo(target) }, 400, 200, ui.TesterOptions{Now: reviewStart})
	wait := target.Sub(reviewStart)%time.Second + time.Millisecond
	tt.Advance(wait)
	if !tt.HasText("0d 00h 00m 59s") {
		t.Errorf("wait %v, texts %q", wait, tt.Texts())
	}
}

func TestCountdownWholeSecondBoundary(t *testing.T) {
	target := reviewStart.Add(65 * time.Second)
	tt := ui.NewTesterWith(func() { CountdownTo(target) }, 400, 200, ui.TesterOptions{Now: reviewStart})
	tt.Advance(time.Second)
	if !tt.HasText("0d 00h 01m 04s") {
		t.Errorf("texts %q", tt.Texts())
	}
}
