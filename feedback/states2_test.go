package feedback

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOfflineAndMaintenance(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			OfflineState(OfflineStateOptions{})
			Maintenance(MaintenanceOptions{Title: "Back soon"})
		})
	}, 400, 600)
	find(t, tt, "You are offline")
	find(t, tt, "Back soon")
	loops(t, tt, "pulse and rock")
	before := baseline()
	click(t, tt, "Retry")
	cues(t, before, sound.Tap)
}

func TestLoadingVeilAndBusy(t *testing.T) {
	loading := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			LoadingVeil(loading.Get, LoadingVeilOptions{}, func() { ui.Text("Report").Style(s.Padding(40)) })
			Busy(loading.Get, "Saving draft", "Draft saved")
		})
	}, 400, 300)
	find(t, tt, "Draft saved")
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.HasText("Loading") {
		t.Fatal("idle veil animates or shows")
	}
	loading.Set(true)
	tt.Frame()
	find(t, tt, "Loading")
	find(t, tt, "Saving draft")
	loops(t, tt, "veil spinner")
	loading.Set(false)
	tt.Frame()
	settles(t, tt, "veil fade out")
	if tt.HasText("Loading") {
		t.Error("veil stayed")
	}
}

func TestUploadProgress(t *testing.T) {
	ups := []Upload{{"a.png", 0.2}, {"b.pdf", 1}}
	gen := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		UploadProgress(func() []Upload {
			gen.Get()
			return ups
		})
	}, 400, 300)
	find(t, tt, "20%")
	find(t, tt, "100%")
	ups = ups[1:]
	gen.Set(gen.Get() + 1)
	tt.Frame()
	settles(t, tt, "row exit")
	if tt.HasText("a.png") {
		t.Error("removed row stayed")
	}
	panics(t, "repeated name", func() {
		render(func() { UploadProgress(func() []Upload { return []Upload{{"a", 0}, {"a", 0}} }) })
	})
}

func TestStepCount(t *testing.T) {
	step := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(300)).Children(func() { StepCount(step.Get, 5, StepCountOptions{}) })
	}, 300, 120)
	find(t, tt, "Step 2 of 5")
	step.Set(3)
	tt.Frame()
	find(t, tt, "Step 3 of 5")
	settles(t, tt, "step fill")
	panics(t, "step past total", func() { render(func() { StepCount(func() int { return 6 }, 5, StepCountOptions{}) }) })
}

func TestTimeLeftBar(t *testing.T) {
	var ends time.Time
	tt := ui.NewTester(func() {
		c := ui.Current()
		if ends.IsZero() {
			ends = c.Now().Add(2 * time.Second)
		}
		ui.Column().Style(s.Width(400)).Children(func() { TimeLeftBar("Session", ends, 2*time.Second) })
	}, 400, 40)
	th := ui.LightTheme()
	r := find(t, tt, "Session")
	at := func(f float32, k s.Color) bool { return tinted(tt, int(r.X+r.W*f), int(r.Y+r.H/2), k) }
	if !at(0.9, th.Accent) {
		t.Error("fresh bar not full")
	}
	tt.Advance(time.Second)
	if !at(0.25, th.Accent) || at(0.75, th.Accent) {
		t.Errorf("half drained: 25%%=%v 75%%=%v", at(0.25, th.Accent), at(0.75, th.Accent))
	}
	if !tt.FrameRequested() {
		t.Error("bar stopped draining")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || !at(0.05, th.Border) {
		t.Errorf("drained bar: pending %v, empty %v", tt.FrameRequested(), at(0.05, th.Border))
	}
	panics(t, "zero total", func() { render(func() { TimeLeftBar("x", time.Time{}, 0) }) })
}

func TestRetryIn(t *testing.T) {
	var at time.Time
	tt := ui.NewTester(func() {
		c := ui.Current()
		if at.IsZero() {
			at = c.Now().Add(2500 * time.Millisecond)
		}
		RetryIn(at, RetryInOptions{})
	}, 300, 100)
	find(t, tt, "Retry in 3 s")
	tt.Advance(time.Second)
	tt.Frame()
	find(t, tt, "Retry in 2 s")
	tt.Advance(2 * time.Second)
	before := baseline()
	click(t, tt, "Retry")
	cues(t, before, sound.Tap)
	far := ui.NewTester(func() { c := ui.Current(); RetryIn(c.Now().AddDate(300, 0, 0), RetryInOptions{}) }, 300, 100)
	if _, ok := far.Find("Retry in 9223372037 s"); !ok {
		t.Errorf("far deadline shows %q", far.Texts())
	}
}

func TestAttentionKeepsContent(t *testing.T) {
	on := ui.NewSignal(false)
	v := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Attention(on.Get, func() {
			ui.TextInput(v).Label("Name")
		})
	}, 300, 100)
	click(t, tt, "Name")
	for _, now := range []bool{false, true, false} {
		on.Set(now)
		tt.Frame()
		if !tt.Focused("Name") {
			t.Fatalf("on=%v: content lost focus", now)
		}
	}
}

func TestErrorListAndFieldError(t *testing.T) {
	var nameEl, emailEl ui.Element
	a, b := ui.NewSignal(""), ui.NewSignal("")
	msg := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.TextInput(a).Key("name").Label("Name").Ref(&nameEl)
			ui.TextInput(b).Key("email").Label("Email").Ref(&emailEl)
			ErrorList([]FormError{{"Name is required", nameEl}, {"Email is invalid", emailEl}}, ErrorListOptions{})
			ui.DynamicOn(msg.Get, func(string) { FieldError(msg.Get()) })
		})
	}, 400, 400)
	before := baseline()
	click(t, tt, "Email is invalid")
	tt.Frame()
	if !tt.Focused("Email") {
		t.Error("click did not focus the field")
	}
	cues(t, before, sound.Tap)
	msg.Set("Too short")
	tt.Frame()
	r, moved := find(t, tt, "Too short"), false
	for range 8 {
		tt.Advance(50 * time.Millisecond)
		moved = moved || find(t, tt, "Too short").X != r.X
	}
	if !moved {
		t.Error("field error did not shake")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Error("shake never settled")
	}
	panics(t, "empty error", func() {
		render(func() { ErrorList([]FormError{{"", nameEl}}, ErrorListOptions{}) })
	})
}

func TestHintAttentionBeacon(t *testing.T) {
	on := true
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Gap(12), s.Padding(20)).Children(func() {
			Hint("Use 8 characters or more.")
			Attention(func() bool { return on }, func() { ui.Button("New") })
			Beacon("What is new", "Charts now export to PNG.")
		})
	}, 400, 400)
	find(t, tt, "Use 8 characters or more.")
	loops(t, tt, "attention and beacon")
	before := baseline()
	click(t, tt, "What is new")
	find(t, tt, "Charts now export to PNG.")
	cues(t, before, sound.Open)
	if !strings.Contains(strings.Join(tt.Texts(), " "), "New") {
		t.Error("attention lost its content")
	}
}
