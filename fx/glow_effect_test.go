package fx

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestGlowEffectKeepsFrame 验动模式持续要帧、static 静帧不空转。
func TestGlowEffectKeepsFrame(t *testing.T) {
	tt := uitest.Open(t, func() {
		GlowEffect(GlowEffectOptions{Mode: GlowRotate}, func() {
			ui.Box().Style(s.Width(200), s.Height(120)).Label("card")
		}).Style(s.Height(160))
	}, 300, 200)
	if !tt.FrameRequested() {
		t.Error("rotate halo asked for no frame")
	}
	tt.Advance(time.Second)
	if !tt.FrameRequested() {
		t.Error("turning halo stopped requesting frames")
	}

	still := uitest.Open(t, func() {
		GlowEffect(GlowEffectOptions{Mode: GlowStatic}, func() {
			ui.Box().Style(s.Width(200), s.Height(120)).Label("card")
		}).Style(s.Height(160))
	}, 300, 200)
	still.Advance(time.Second)
	if still.FrameRequested() {
		t.Error("static halo kept requesting frames")
	}
	if r := find(t, still, "card"); r.W <= 0 {
		t.Error("content did not render")
	}
}
