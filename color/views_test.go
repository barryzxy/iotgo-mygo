package color

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPaletteGrowsLightToDark(t *testing.T) {
	base := s.RGB(40, 110, 220)
	var shades []string
	// 视图只装配一轮：调色板晚一帧才出现 —— s.Enter 要父级上一帧已经布局过，
	// 首帧就摆好的件按 1.0 的口径直接落在静止位。
	shown := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.DynamicOn(shown.Get, func(bool) {
			_, ch, h := oklch(base)
			shades = shades[:0]
			for i := range 5 {
				shades = append(shades, hexOf(s.Oklch(float32(0.95-0.7*float64(i)/4), float32(ch), float32(h)).SRGB()))
			}
			Palette(base, PaletteOptions{Steps: 5})
		})
	}, 600, 120)
	shown.Set(true)
	tt.Frame()
	if !framePending(tt) {
		t.Error("steps did not grow in")
	}
	settles(t, tt, "Palette")
	first, last := find(t, tt, shades[0]), find(t, tt, shades[4])
	if first.X >= last.X {
		t.Error("light is not first")
	}
	if a, _ := parseHex(shades[0]); luminance(a) < 0.7 {
		t.Errorf("lightest %s is dark", shades[0])
	}
	panics(t, "one step", func() { render(func() { Palette(base, PaletteOptions{Steps: 1}) }) })
}

func TestContrastMarks(t *testing.T) {
	bg := s.RGB(255, 255, 255)
	ink := ui.NewSignal(s.RGB(118, 118, 118))
	// 视图只装配一轮：前景换成信号喂进 DynamicOn，读数与标记才跟着变。
	tt := ui.NewTester(func() {
		ui.DynamicOn(ink.Get, func(fg s.Color) { Contrast(fg, bg, ContrastOptions{}) })
	}, 500, 200)
	if !tt.HasText("4.54:1") {
		t.Fatalf("texts %q", tt.Texts())
	}
	find(t, tt, "AA passes")
	find(t, tt, "AAA fails")
	ink.Set(s.RGB(0, 0, 0))
	tt.Frame()
	settles(t, tt, "Contrast")
	if !tt.HasText("21.00:1") {
		t.Errorf("black on white %q", tt.Texts())
	}
	find(t, tt, "AAA passes")
}

func TestColorNameNearest(t *testing.T) {
	names := []NamedColor{{"Red", s.RGB(255, 0, 0)}, {"Green", s.RGB(0, 128, 0)}, {"Blue", s.RGB(0, 0, 255)}}
	value := ui.NewSignal(s.RGB(240, 20, 30))
	tt := ui.NewTester(func() {
		ui.DynamicOn(value.Get, func(v s.Color) { ColorName(v, names) })
	}, 400, 100)
	if !tt.HasText("Red") {
		t.Fatalf("texts %q", tt.Texts())
	}
	value.Set(s.RGB(20, 150, 40))
	tt.Frame()
	if !tt.HasText("Green") {
		t.Errorf("after change %q", tt.Texts())
	}
	panics(t, "no names", func() { render(func() { ColorName(value.Peek(), nil) }) })
}

func TestBeforeAfter(t *testing.T) {
	after := ui.NewSignal(s.RGB(0, 0, 255))
	tt := ui.NewTester(func() {
		ui.DynamicOn(after.Get, func(c s.Color) { BeforeAfter(s.RGB(255, 0, 0), c, BeforeAfterOptions{}) })
	}, 400, 200)
	settles(t, tt, "BeforeAfter")
	if !tt.HasText("Before") || !tt.HasText("#FF0000") || !tt.HasText("#0000FF") {
		t.Fatalf("texts %q", tt.Texts())
	}
	after.Set(s.RGB(0, 200, 0))
	tt.Frame()
	if !tt.HasText("#00C800") {
		t.Errorf("after change %q", tt.Texts())
	}
}

func TestThemePreviewFollowsTheme(t *testing.T) {
	dark := ui.NewSignal(false)
	var th *ui.Theme
	tt := ui.NewTester(func() {
		ui.DynamicOn(dark.Get, func(d bool) {
			th = ui.LightTheme()
			if d {
				th = ui.DarkTheme()
			}
			ThemePreview("Preview", th)
		})
	}, 400, 300)
	r := find(t, tt, "Preview")
	px := func() s.Color {
		p := tt.Image().RGBAAt(int(r.X+r.W-8), int(r.Y+r.H-8))
		return s.RGB(p.R, p.G, p.B)
	}
	if !close(px(), th.Background) {
		t.Fatalf("light corner %v, want %v", px(), th.Background)
	}
	dark.Set(true)
	tt.Frame()
	settles(t, tt, "ThemePreview")
	if !close(px(), th.Background) {
		t.Errorf("dark corner %v, want %v", px(), th.Background)
	}
}

func TestColorBlindRows(t *testing.T) {
	red := s.RGB(255, 0, 0)
	tt := ui.NewTester(func() { ColorBlind([]s.Color{red}, ColorBlindOptions{}) }, 500, 300)
	settles(t, tt, "ColorBlind")
	for k, name := range []string{"Protan", "Deutan", "Tritan"} {
		find(t, tt, name)
		find(t, tt, hexOf(seen(red, k)))
	}
	if hexOf(seen(red, 0)) == hexOf(red) {
		t.Error("protan red looks unchanged")
	}
	panics(t, "no colors", func() { render(func() { ColorBlind(nil, ColorBlindOptions{}) }) })
}
