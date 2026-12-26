package flow

import (
	"os"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestMinimapScale 验缩略图比例取宽、高中更紧的一边；无尺寸为 0。
func TestMinimapScale(t *testing.T) {
	wide := &Doc{Width: 880, Height: 300}
	if got, want := minimapScale(wide, minimapWide, minimapTall), float32(minimapWide)/880; got != want {
		t.Errorf("a wide screen scaled to %v, want its width to be the bound at %v", got, want)
	}
	tall := &Doc{Width: 200, Height: 900}
	if got, want := minimapScale(tall, minimapWide, minimapTall), float32(minimapTall)/900; got != want {
		t.Errorf("a tall screen scaled to %v, want its height to be the bound at %v", got, want)
	}
	if got := minimapScale(&Doc{}, minimapWide, minimapTall); got != 0 {
		t.Errorf("a screen of no size scaled to %v, want nothing drawn", got)
	}
}

// TestWindowBoxStaysOnTheScreen 验视口框反映滚动与可用区域且不越界。
func TestWindowBoxStaysOnTheScreen(t *testing.T) {
	board := &Doc{Width: 800, Height: 400}
	avail := ui.Rect{W: 200, H: 100}
	if got := windowBox(board, 100, 50, avail, 1); got != (Box{X: 100, Y: 50, W: 200, H: 100}) {
		t.Errorf("a hundred down and right came back %v", got)
	}
	// 放大后同区域只见更少内容，滚动量为内容 DIP。
	if got := windowBox(board, 200, 0, avail, 2); got != (Box{X: 100, W: 100, H: 50}) {
		t.Errorf("zoomed to two came back %v", got)
	}
	if got := windowBox(board, 5000, 5000, avail, 1); got != (Box{X: 600, Y: 300, W: 200, H: 100}) {
		t.Errorf("scrolled past the far corner came back %v, want it held there", got)
	}
}

// TestMinimapPressScrolls 验点缩略图远端可把画布滚到对应角落。
func TestMinimapPressScrolls(t *testing.T) {
	var view View
	view.SetZoom(2)
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	clickXY(tt, r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X() <= 0 {
		t.Errorf("a press at the map's far end left the canvas scrolled to %v", view.Scroll.X())
	}
	quiet(t, tt)
}

// TestMinimapDragScrolls 验按住拖动跟随指针，仅悬停不改滚动。
func TestMinimapDragScrolls(t *testing.T) {
	var view View
	view.SetZoom(2)
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	pressXY(tt, r.X+4, r.Y+r.H/2)
	tt.Frame()
	moveXY(tt, r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X() <= 0 {
		t.Fatalf("a drag across the map left the canvas at %v", view.Scroll.X())
	}
	releaseXY(tt, r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	held := view.Scroll.X()
	moveXY(tt, r.X+4, r.Y+r.H/2)
	tt.Frame()
	if view.Scroll.X() != held {
		t.Errorf("passing over the map moved the canvas from %v to %v", held, view.Scroll.X())
	}
	quiet(t, tt)
}

// TestMinimapGrabSoundsOnce 验抓起缩略图整段拖动只响一次 Swipe。
func TestMinimapGrabSoundsOnce(t *testing.T) {
	var view View
	view.SetZoom(2)
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:     boardDoc(),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true},
		})
	}, 400, 200)
	tt.Frame()
	r, ok := tt.Find("Overview")
	if !ok {
		t.Fatal("a screen asked for an overview drew none")
	}
	before := baseline()
	pressXY(tt, r.X+4, r.Y+r.H/2)
	tt.Frame()
	moveXY(tt, r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	releaseXY(tt, r.X+r.W-4, r.Y+r.H/2)
	tt.Frame()
	cues(t, before, sound.Swipe)
	quiet(t, tt)
}

// TestMinimapNeedsTheAsk 验未开启时不绘制 Overview。
func TestMinimapNeedsTheAsk(t *testing.T) {
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{Doc: boardDoc(), Options: ViewOptions{EnableZoom: true}})
	}, 400, 200)
	tt.Frame()
	if _, ok := tt.Find("Overview"); ok {
		t.Error("a screen that was not asked for one grew an overview")
	}
	quiet(t, tt)
}

// TestMinimapAsksNoFrames 验缩略图与端口标记不额外要帧。
func TestMinimapAsksNoFrames(t *testing.T) {
	var view View
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:     screenOf(FlowNone),
			View:    &view,
			Options: ViewOptions{EnableMinimap: true, ShowPorts: true},
		})
	}, 400, 200)
	if n := paintsAt(tt); n > 3 {
		t.Errorf("a still screen with an overview asked for %d frames", n)
	}
	quiet(t, tt)
}

// TestMinimapPicture 在设 MM_FRAMES 时保存缩略图与端口示意 PNG。
func TestMinimapPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write a minimap picture")
	}
	var view View
	view.SetZoom(1.5)
	tt := uitest.Open(t, func() {
		Diagram(DiagramProps{
			Doc:    screenOf(FlowForward),
			View:   &view,
			Values: Snapshot{"link.main": {State: StateOn, Valid: true}},
			Options: ViewOptions{
				EnableZoom: true, EnablePan: true, ShowFitButton: true,
				EnableMinimap: true, ShowPorts: true,
			},
		})
	}, 900, 500)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveShot(t, dir, "flow-overview.png", tt.Image())
	quiet(t, tt)
}
