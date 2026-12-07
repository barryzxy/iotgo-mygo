package fx

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScenesMove(t *testing.T) {
	hi := func() func() { return func() { ui.Text("Hi") } }
	scenes := []struct {
		name string
		view func(c *ui.Context) ui.Element
	}{
		{"GridBackdrop", func() ui.Element { return GridBackdrop(hi()) }},
		{"DotBackdrop", func() ui.Element { return DotBackdrop(hi()) }},
		{"GradientBackdrop", func() ui.Element { return GradientBackdrop(hi()) }},
		{"Aurora", func() ui.Element { return Aurora(hi()) }},
		{"Starfield", func() ui.Element { return Starfield(hi()) }},
		{"Particles", func() ui.Element { return Particles(hi()) }},
		{"Snowfall", func() ui.Element { return Snowfall(hi()) }},
		{"Rainfall", func() ui.Element { return Rainfall(hi()) }},
		{"Bubbles", func() ui.Element { return Bubbles(hi()) }},
		{"Meteors", func() ui.Element { return Meteors(hi()) }},
		{"Sparkles", func() ui.Element { return Sparkles(hi()) }},
		{"BorderBeam", func() ui.Element { return BorderBeam(hi()) }},
		{"ConicBorder", func() ui.Element { return ConicBorder(hi()) }},
		{"ShineBorder", func() ui.Element { return ShineBorder(hi()) }},
		{"RetroGrid", func() ui.Element { return RetroGrid(hi()) }},
		{"RippleBackdrop", func() ui.Element { return RippleBackdrop(hi()) }},
		{"FlowingText", func() ui.Element { return FlowingText("Flowing") }},
		{"ShinyText", func() ui.Element { return ShinyText("Shiny") }},
	}
	for _, s := range scenes {
		text := s.name == "FlowingText" || s.name == "ShinyText"
		box := "scene"
		if text {
			box = strings.TrimSuffix(s.name, "Text")
		}
		t.Run(s.name, func(t *testing.T) { checkScene(t, s.name, box, s.view) })
	}
}

// checkScene checks the loop, the box and reduced motion.
func checkScene(t *testing.T, name, box string, view func(c *ui.Context) ui.Element) {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			if e := view(); box == "scene" {
				e.Label("scene")
			}
		})
	}, 300, 220)
	if box == "scene" {
		find(t, tt, "Hi")
	}
	moves(t, tt, name)
	r := find(t, tt, box)
	// One pixel more holds the antialiased edge.
	r = ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
	if out := ink(tt, ui.Rect{W: 300, H: 220}) - ink(tt, r); out != 0 {
		t.Errorf("%s paints %d pixels outside its box", name, out)
	}
	holds(t, tt, name)
}

func TestGridBackdropDrawsHairlines(t *testing.T) {
	tt := ui.NewTester(func() { GridBackdrop(func() {}) }, 300, 200)
	if n := count(tt, ui.Rect{W: 300, H: 160}, ui.LightTheme().Border); n < 300 {
		t.Errorf("grid lines: %d border pixels", n)
	}
}

func TestGradientBackdropBlends(t *testing.T) {
	tt := ui.NewTester(func() { GradientBackdrop(func() {}) }, 300, 200)
	img, bg := tt.Image(), ui.LightTheme().Background
	a, b := img.RGBAAt(4, 4), img.RGBAAt(296, 156)
	if a == b || (a.R == bg.R && a.G == bg.G && a.B == bg.B) {
		t.Errorf("corners %v and %v", a, b)
	}
}

func TestRetroGridBelowHorizon(t *testing.T) {
	tt := ui.NewTester(func() { RetroGrid(func() {}) }, 300, 200)
	bg := ui.LightTheme().Background
	if count(tt, ui.Rect{W: 300, H: 60}, bg) != 300*60 || count(tt, ui.Rect{Y: 80, W: 300, H: 80}, bg) == 300*80 {
		t.Error("grid not confined below the horizon")
	}
}

func TestBackdropsNeedContent(t *testing.T) {
	panics(t, "nil content", func() { render(func() { Starfield(nil) }) })
	panics(t, "empty text", func() { render(func() { ShinyText("") }) })
}
