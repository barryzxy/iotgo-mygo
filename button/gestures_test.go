package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRippleButton(t *testing.T) {
	tt := uitest.Open(t, func() { RippleButton("Ripple") }, 300, 200)
	before := baseline()
	if err := tt.Click("Ripple"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if !appended(before, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}

func TestRippleButtonPressOrigin(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(50)).Children(func() { RippleButton("Ripple") })
	}, 300, 200)
	r := find(t, tt, "Ripple")
	pressX, pressY := int(r.X+6), int(r.Y+r.H-4)
	releaseX, releaseY := int(r.X+r.W-6), int(r.Y+r.H-4)
	beforePress := tt.Image().RGBAAt(pressX, pressY)
	beforeRelease := tt.Image().RGBAAt(releaseX, releaseY)
	pressXY(tt, float32(pressX), float32(pressY))
	moveXY(tt, 290, 10)
	moveXY(tt, float32(releaseX), float32(releaseY))
	releaseXY(tt, float32(releaseX), float32(releaseY))
	tt.Advance(50 * time.Millisecond)
	img := tt.Image()
	if img.RGBAAt(pressX, pressY) == beforePress {
		t.Error("ripple did not start at the press point")
	}
	if img.RGBAAt(releaseX, releaseY) != beforeRelease {
		t.Error("ripple started at the release point")
	}
	quiet(t, tt)
}

func TestMagneticButton(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(50)).Children(func() { MagneticButton("Magnetic") })
	}, 300, 200)
	before := find(t, tt, "Magnetic")
	r := before
	moveXY(tt, r.X+2, r.Y+r.H/2)
	tt.Advance(400 * time.Millisecond)
	if moved := find(t, tt, "Magnetic"); moved.X >= before.X {
		t.Errorf("button did not lean: %v to %v", before, moved)
	}
	moveXY(tt, 290, 190)
	tt.Advance(400 * time.Millisecond)
	if got := find(t, tt, "Magnetic"); got.X < before.X-0.5 || got.X > before.X+0.5 {
		t.Errorf("button did not return: %v to %v", before, got)
	}
	taps := baseline()
	if err := tt.Click("Magnetic"); err != nil {
		t.Fatal(err)
	}
	if !appended(taps, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}

func TestShimmerButton(t *testing.T) {
	tt := uitest.Open(t, func() { ShimmerButton("Shimmer") }, 300, 200)
	if !tt.FrameRequested() {
		t.Error("shimmer did not loop")
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Error("shimmer stopped")
	}
	taps := baseline()
	if err := tt.Click("Shimmer"); err != nil {
		t.Fatal(err)
	}
	if !appended(taps, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}

func TestPulseButton(t *testing.T) {
	tt := uitest.Open(t, func() { PulseButton("Pulse") }, 300, 200)
	if !tt.FrameRequested() {
		t.Error("pulse did not loop")
	}
	taps := baseline()
	if err := tt.Click("Pulse"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "PulseButton click")
	if !appended(taps, sound.Tap) || tt.FrameRequested() {
		t.Error("pulse kept running after click")
	}
	quiet(t, tt)
}

func TestArrowButton(t *testing.T) {
	tt := uitest.Open(t, func() { ArrowButton("Continue") }, 300, 200)
	r := find(t, tt, "Continue")
	moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
	settles(t, tt, "ArrowButton hover")
	taps := baseline()
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if !appended(taps, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}
