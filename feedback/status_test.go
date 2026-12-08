package feedback

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStatusLines(t *testing.T) {
	saving := ui.NewSignal(true)
	sync := ui.NewSignal(Syncing)
	conn := ui.NewSignal(Reconnecting)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			SaveStatus(saving.Get, SaveStatusOptions{})
			SyncStatus(sync.Get, SyncStatusOptions{})
			ConnectionStatus(conn.Get, ConnectionStatusOptions{})
			LiveDot(LiveDotOptions{})
		})
	}, 300, 200)
	for _, s := range []string{"Saving…", "Syncing", "Reconnecting", "LIVE"} {
		find(t, tt, s)
	}
	saving.Set(false)
	sync.Set(SyncFailed)
	conn.Set(Online)
	tt.Frame()
	for _, s := range []string{"Saved", "Sync failed", "Online"} {
		find(t, tt, s)
	}
	panics(t, "bad sync", func() { render(func() { SyncStatus(func() SyncState { return 9 }, SyncStatusOptions{}) }) })
	panics(t, "bad connection", func() { render(func() { ConnectionStatus(func() Connection { return 9 }, ConnectionStatusOptions{}) }) })
}

func TestQuotaAndStorage(t *testing.T) {
	used := ui.NewSignal(50.0)
	var th ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		ui.Column().Style(style.Gap(8), style.Width(300)).Children(func() {
			QuotaBar("Seats", used.Get, 100, QuotaBarOptions{})
			StorageBar("Disk", []StoragePart{{"Photos", 40, th.Accent}, {"Apps", 20, th.Success}}, 128, StorageBarOptions{})
		})
	}, 300, 200)
	find(t, tt, "50 of 100")
	find(t, tt, "40 GB")
	settles(t, tt, "bars grow")
	used.Set(90)
	tt.Frame()
	tt.Advance(2 * time.Second)
	r := find(t, tt, "Seats")
	p := tt.Image().RGBAAt(5, int(r.Y+r.H)+8)
	if p.R != th.Warning.R || p.G != th.Warning.G {
		t.Errorf("quota at 90%% is %v, want warning %v", p, th.Warning)
	}
	panics(t, "parts over total", func() {
		render(func() { StorageBar("x", []StoragePart{{"A", 10, th.Accent}}, 5, StorageBarOptions{}) })
	})
}

func TestMeters(t *testing.T) {
	score := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Gap(8), style.Width(300)).Children(func() {
			Strength("Password", score.Get, StrengthOptions{})
			Battery("Battery", 0.15, false)
		})
	}, 300, 300)
	find(t, tt, "Weak")
	score.Set(4)
	tt.Frame()
	find(t, tt, "Strong")
	settles(t, tt, "meters")
	panics(t, "score 5", func() { render(func() { Strength("x", func() int { return 5 }, StrengthOptions{}) }) })
	tt2 := ui.NewTester(func() { Battery("Battery", 0.5, true) }, 200, 100)
	loops(t, tt2, "charging bolt")
}

func TestLevelMeter(t *testing.T) {
	level := ui.NewSignal(0.9)
	tt := ui.NewTester(func() { LevelMeter("Mic", level.Get) }, 200, 60)
	th := ui.LightTheme()
	r := find(t, tt, "Mic")
	lit := func(i int, k style.Color) bool { return tinted(tt, int(r.X)+i*8+3, int(r.Y+r.H)-2, k) }
	tt.Advance(time.Second)
	if !lit(9, th.Warning) || lit(10, th.Danger) {
		t.Errorf("level 0.9: bar 9 %v, bar 10 %v", lit(9, th.Warning), lit(10, th.Danger))
	}
	level.Set(0.1)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !lit(0, th.Success) || lit(5, th.Success) || !lit(9, th.Warning) {
		t.Errorf("drop: bar 0 %v, bar 5 %v, peak %v", lit(0, th.Success), lit(5, th.Success), lit(9, th.Warning))
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || lit(9, th.Warning) {
		t.Errorf("peak rest: pending %v, held %v", tt.FrameRequested(), lit(9, th.Warning))
	}
	panics(t, "NaN level", func() { render(func() { LevelMeter("x", func() float64 { return math.NaN() }) }) })
}

func TestSignal(t *testing.T) {
	strength := ui.NewSignal(2)
	tt := ui.NewTester(func() { Signal("Wi-Fi", strength.Get) }, 200, 60)
	th := ui.LightTheme()
	r := find(t, tt, "Wi-Fi")
	lit := func(i int) bool { return tinted(tt, int(r.X)+i*6+2, int(r.Y+r.H)-2, th.Text) }
	settles(t, tt, "bars rise")
	if !lit(0) || !lit(1) || lit(2) || lit(3) {
		t.Errorf("strength 2: %v %v %v %v", lit(0), lit(1), lit(2), lit(3))
	}
	strength.Set(4)
	tt.Frame()
	settles(t, tt, "bars fill")
	if !lit(3) {
		t.Error("strength 4: top bar dark")
	}
	panics(t, "signal 5", func() { render(func() { Signal("x", func() int { return 5 }) }) })
}

func TestServiceStatus(t *testing.T) {
	tt := ui.NewTester(func() {
		ServiceStatus([]Service{{"API", Operational, 0.9998}, {"Search", Degraded, 0.97}}, ServiceStatusOptions{})
	}, 400, 200)
	find(t, tt, "99.98%")
	find(t, tt, "Degraded")
	settles(t, tt, "rows arrive")
	panics(t, "bad state", func() {
		render(func() { ServiceStatus([]Service{{"A", 7, 1}}, ServiceStatusOptions{}) })
	})
}

func TestAnnouncementBar(t *testing.T) {
	tt := ui.NewTester(func() {
		AnnouncementBar([]string{"Free shipping", "New colors"}, AnnouncementBarOptions{Every: time.Second})
	}, 400, 80)
	find(t, tt, "Free shipping")
	tt.Advance(1100 * time.Millisecond)
	find(t, tt, "New colors")
	tt.Advance(time.Second)
	find(t, tt, "Free shipping")
	if !tt.FrameRequested() && !tt.Animating() {
		t.Error("rotation stopped")
	}
}

func TestUndoToast(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		UndoToast("Message deleted", open, UndoToastOptions{For: 2 * time.Second})
	}, 500, 200)
	before := baseline()
	click(t, tt, "Undo")
	if open.Get() {
		t.Fatalf("open %v", open.Get())
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(2500 * time.Millisecond)
	if open.Get() {
		t.Error("toast did not expire")
	}
	open.Set(true)
	tt.Frame()
	click(t, tt, "Close")
	cues(t, before, sound.Tap, sound.Close)
}

func TestUnlockToast(t *testing.T) {
	open := ui.NewSignal(true)
	before := baseline()
	tt := ui.NewTester(func() { UnlockToast("First streak", "Seven days in a row.", open) }, 500, 200)
	find(t, tt, "First streak")
	settles(t, tt, "shine")
	tt.Frame()
	cues(t, before, sound.Success)
}
