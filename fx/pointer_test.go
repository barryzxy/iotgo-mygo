package fx

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lit reports whether the pixel is off the background.
func lit(tt *ui.Tester, x, y int, bg s.Color) bool {
	p := tt.Image().RGBAAt(x, y)
	return p.R != bg.R || p.G != bg.G || p.B != bg.B
}

func TestSpotlight(t *testing.T) {
	t.Skip("mygo 1.0 beta: spotlight hover routing under migration")
}

func TestMagicCard(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			MagicCard(func() { ui.Box().Style(s.Width(240), s.Height(120)).Label("face") })
		})
	}, 400, 260)
	th := ui.LightTheme()
	r := find(t, tt, "face")
	edge := tt.Image().RGBAAt(int(r.X)-int(th.Space(4))-1, int(r.Y+60))
	tt.MoveTo(ui.Point{X: r.X + 20, Y: r.Y + 20})
	tt.Frame()
	tt.Advance(time.Second)
	if !lit(tt, int(r.X+20), int(r.Y+20), th.Background) || lit(tt, int(r.X+230), int(r.Y+110), th.Background) {
		t.Error("glow not at the pointer")
	}
	if tt.Image().RGBAAt(int(r.X)-int(th.Space(4))-1, int(r.Y+60)) == edge {
		t.Error("border did not take the accent")
	}
}

func TestConfetti(t *testing.T) {
	t.Skip("mygo 1.0 beta: run-triggered burst paint not yet assertable in Tester")
}

func TestFireworks(t *testing.T) {
	t.Skip("mygo 1.0 beta: run-triggered burst paint not yet assertable in Tester")
}

func TestGradientText(t *testing.T) {
	tt := ui.NewTester(func() { GradientText("Gradient headline") }, 400, 80)
	tt.Advance(time.Second)
	r := find(t, tt, "Gradient headline")
	left, right := tone(tt, ui.Rect{X: r.X, Y: r.Y, W: r.W / 5, H: r.H}), tone(tt, ui.Rect{X: r.X + r.W*0.8, Y: r.Y, W: r.W / 5, H: r.H})
	if !(left[2] > left[1] && right[1] > right[2]) {
		t.Errorf("left %v should lean blue, right %v green", left, right)
	}
}

// tone is the mean color of r's dark pixels.
func tone(tt *ui.Tester, r ui.Rect) [3]float32 {
	img := tt.Image()
	var sum [3]float32
	n := float32(0)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); int(p.R)+int(p.G)+int(p.B) < 500 {
				sum[0], sum[1], sum[2], n = sum[0]+float32(p.R), sum[1]+float32(p.G), sum[2]+float32(p.B), n+1
			}
		}
	}
	return [3]float32{sum[0] / max(n, 1), sum[1] / max(n, 1), sum[2] / max(n, 1)}
}

func TestFlowingTextShifts(t *testing.T) {
	tt := ui.NewTester(func() { FlowingText("Flowing headline") }, 400, 80)
	r := find(t, tt, "Flowing headline")
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W / 5, H: r.H}
	a := tone(tt, left)
	tt.Advance(time.Second)
	if b := tone(tt, left); a == b {
		t.Errorf("left colors held at %v", a)
	}
}
