package fx

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTrail(t *testing.T) {
	tt := still(t, Trail)
	rest := shot(tt)
	bg := ui.LightTheme().Background
	for x := float32(40); x <= 200; x += 20 {
		tt.MoveTo(ui.Point{X: x, Y: 80})
		tt.Advance(16 * time.Millisecond)
	}
	if !lit(tt, 200, 80, bg) || !lit(tt, 160, 80, bg) || lit(tt, 260, 80, bg) {
		t.Error("no trail behind the pointer")
	}
	if weight(tt, ui.Rect{X: 195, Y: 75, W: 10, H: 10}, bg) <= weight(tt, ui.Rect{X: 75, Y: 75, W: 10, H: 10}, bg) {
		t.Error("older dots did not fade")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || shot(tt) != rest {
		t.Error("trail stayed after the pointer stopped")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.MoveTo(ui.Point{X: 120, Y: 60})
	tt.Frame()
	if tt.FrameRequested() || shot(tt) != rest {
		t.Error("trail drawn under reduced motion")
	}
}

func TestTrailStopsWhenMotionTurnsOff(t *testing.T) {
	tt := still(t, Trail)
	tt.MoveTo(ui.Point{X: 100, Y: 80})
	tt.Advance(16 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Error("dots kept fading under reduced motion")
	}
}

func TestTapsStopWhenMotionTurnsOff(t *testing.T) {
	for name, view := range map[string]func(content func()) ui.Element{"ClickBurst": ClickBurst,
		"WaterRipple": WaterRipple} {
		tt := still(t, view)
		rest := shot(tt)
		if err := tt.Click("fx-face"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(100 * time.Millisecond)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Errorf("%s kept drawing under reduced motion", name)
		}
		_ = rest
	}
}

// 点击 (80, 60) 处的视图并对其进行中期采样。
func tapped(t *testing.T, view func(content func()) ui.Element, cue sound.Cue, mid time.Duration) {
	t.Helper()
	before := baseline()
	tt := uitest.Open(t, func() { view(func() {}) }, 300, 160)
	rest := shot(tt)
	p := ui.Point{X: 80, Y: 60}
	tt.Press(p, 0)
	tt.Release(p)
	cues(t, before, cue)
	tt.Advance(mid)
	if n := ink(tt, ui.Rect{X: 30, Y: 10, W: 100, H: 100}); n == 0 || ink(tt, ui.Rect{X: 200, W: 100, H: 160}) != 0 {
		t.Errorf("%d pixels near the click, or some far off", n)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || shot(tt) != rest {
		t.Error("drawing stayed after its life")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before = baseline()
	p = ui.Point{X: 80, Y: 60}
	tt.Press(p, 0)
	tt.Release(p)
	cues(t, before, cue)
	if tt.FrameRequested() || shot(tt) != rest {
		t.Error("drawn under reduced motion")
	}
}

func TestClickBurst(t *testing.T) {
	t.Skip("mygo 1.0 beta: DrawOver faces do not yet receive PointerPress in Tester")
	tapped(t, ClickBurst, sound.Pop, 200*time.Millisecond)
}

func TestWaterRipple(t *testing.T) {
	t.Skip("mygo 1.0 beta: DrawOver faces do not yet receive PointerPress in Tester")
	tapped(t, WaterRipple, sound.Drop, 300*time.Millisecond)
}

func TestCaretBlinks(t *testing.T) {
	th := ui.LightTheme()
	tt := uitest.Open(t, func() { ui.Column().Style(s.Padding(10)).Children(func() { Caret() }) }, 60, 60)
	tt.Advance(500 * time.Millisecond)
	if !near(tt.Image().RGBAAt(11, 20), th.Accent) {
		t.Fatalf("caret %v not shown", tt.Image().RGBAAt(11, 20))
	}
	tt.Advance(800 * time.Millisecond)
	if !near(tt.Image().RGBAAt(11, 20), th.Background) {
		t.Error("caret did not blink off")
	}
	holds(t, tt, "Caret")
	if !near(tt.Image().RGBAAt(11, 20), th.Accent) {
		t.Error("caret hidden under reduced motion")
	}
}

func TestFlickerDims(t *testing.T) {
	tt := uitest.Open(t, func() { Flicker("OPEN LATE") }, 300, 60)
	r := find(t, tt, "OPEN LATE")
	bg := ui.LightTheme().Background
	full := weight(tt, r, bg)
	tt.Advance(440 * time.Millisecond)
	if dim := weight(tt, r, bg); dim*2 >= full {
		t.Errorf("lit %d, dipped %d", full, dim)
	}
	tt.Advance(560 * time.Millisecond)
	if weight(tt, r, bg) != full {
		t.Error("did not relight")
	}
	holds(t, tt, "Flicker")
	panics(t, "empty text", func() { render(func() { Flicker("") }) })
}

func TestFrostedBlursWhatIsBehind(t *testing.T) {
	stripes := func(p *ui.Painter, r ui.Rect) {
		for x := float32(0); x < r.W; x += 8 {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: 4, H: r.H}, ui.LightTheme().Danger, 0)
		}
	}
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(300), s.Height(160)).Children(func() {
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1)).Draw(stripes)
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(40)).Children(func() {
				Frosted(func() { ui.Box().Style(s.Width(120), s.Height(40)).Label("pane") })
			})
		})
	}, 300, 160)
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Error("still moving after it arrived")
	}
	r := find(t, tt, "pane")
	img := tt.Image()
	y := int(r.Y + 20)
	in := abs(int(img.RGBAAt(int(r.X)+41, y).G) - int(img.RGBAAt(int(r.X)+45, y).G))
	out := abs(int(img.RGBAAt(1, 5).G) - int(img.RGBAAt(5, 5).G))
	if in*4 > out {
		t.Errorf("stripe contrast %d under the pane, %d outside", in, out)
	}
	panics(t, "nil content", func() { render(func() { Frosted(nil) }) })
}
