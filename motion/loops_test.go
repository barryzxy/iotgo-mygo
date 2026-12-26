package motion

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// padded builds content inside room to move.
func padded(content func()) func() {
	return func() {
		ui.Column().Style(s.Padding(40)).Children(content)
	}
}

// moves checks measure changes within 600 ms, then loops.
func moves(t *testing.T, tt *ui.Tester, what string, measure func() float32) {
	t.Helper()
	a := measure()
	changed := false
	for range 6 {
		tt.Advance(100 * time.Millisecond)
		changed = changed || measure() != a
	}
	if !changed {
		t.Errorf("%s: did not move", what)
	}
	loops(t, tt, what)
}

// stillUnderReduceMotion checks a loop stops when asked for less motion.
func stillUnderReduceMotion(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Errorf("%s: loops under reduced motion", what)
	}
}

func TestBob(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Bob(func() { dot() }) }), 200, 200)
	moves(t, tt, "bob", func() float32 { return find(t, tt, "dot").Y })
	stillUnderReduceMotion(t, tt, "bob")
	quiet(t, tt)

}

func TestBreathe(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Breathe(func() { dot() }) }), 200, 200)
	r := find(t, tt, "dot")
	moves(t, tt, "breathe", func() float32 { return float32(tt.Image().RGBAAt(int(r.X+20), int(r.Y+20)).G) })
	stillUnderReduceMotion(t, tt, "breathe")
	quiet(t, tt)

}

func TestBeat(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Beat(func() { dot() }) }), 200, 200)
	moves(t, tt, "beat", func() float32 { return find(t, tt, "dot").W })
	stillUnderReduceMotion(t, tt, "beat")
	quiet(t, tt)

}

func TestSpinning(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Spinning(func() { dot() }) }), 200, 200)
	moves(t, tt, "spin", func() float32 { return find(t, tt, "dot").W })
	quiet(t, tt)

}

func TestOrbit(t *testing.T) {
	tt := uitest.Open(t, func() {
		Orbit(3, func(i int) { ui.Text(fmt.Sprint("p", i)) }, OrbitOptions{})
	}, 200, 200)
	moves(t, tt, "orbit", func() float32 { return find(t, tt, "p0").X })
	panics(t, "no items", func() { render(func() { Orbit(0, func(int) {}, OrbitOptions{}) }) })
	panics(t, "NaN radius", func() {
		render(func() { Orbit(1, func(int) {}, OrbitOptions{Radius: float32(nan())}) })
	})
	quiet(t, tt)

}

// kicks checks run changes start motion; first builds rest.
func kicks(t *testing.T, run *ui.Signal[uint64], tt *ui.Tester, what string, measure func() float32) {
	t.Helper()
	if tt.FrameRequested() {
		t.Errorf("%s: moves on first build", what)
	}
	a := measure()
	run.Set(1)
	tt.Frame()
	changed := false
	for range 8 {
		tt.Advance(40 * time.Millisecond)
		changed = changed || measure() != a
	}
	if !changed {
		t.Errorf("%s: run change did not move it", what)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || measure() != a {
		t.Errorf("%s: did not come to rest where it started", what)
	}
}

func TestShake(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, padded(func() { Shake(run, func() { dot() }) }), 200, 200)
	kicks(t, run, tt, "shake", func() float32 { return find(t, tt, "dot").X })
	quiet(t, tt)

}

func TestWiggle(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, padded(func() { Wiggle(run, func() { dot() }) }), 200, 200)
	kicks(t, run, tt, "wiggle", func() float32 { return find(t, tt, "dot").W })
	quiet(t, tt)

}

func TestJump(t *testing.T) {
	run := ui.NewSignal(uint64(0))
	tt := uitest.Open(t, padded(func() { Jump(run, func() { dot() }) }), 200, 200)
	kicks(t, run, tt, "jump", func() float32 { return find(t, tt, "dot").Y })
	quiet(t, tt)

}
