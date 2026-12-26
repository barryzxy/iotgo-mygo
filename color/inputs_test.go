package color

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// retype replaces the focused field's text.
func retype(tt *ui.Tester, s string) {
	tt.Command("selectAll")
	tt.Type(s)
	tt.Frame()
}

func TestPickerCuesOnClose(t *testing.T) {
	value, changed := style.RGB(200, 40, 40), 0
	tt := uitest.Open(t, func() {
		// 1.0 没有 .Changed()：数件自己的 OnChange。
		ColorPicker("Brand", &value).OnChange(func() { changed++ })
	}, 500, 600)
	before := baseline()
	click(t, tt, "Brand")
	click(t, tt, "Hex")
	retype(tt, "00FF00")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != style.RGB(0, 255, 0) || changed == 0 {
		t.Fatalf("value %v, changed %d", value, changed)
	}
	cues(t, before)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	cues(t, before, sound.Select)
	click(t, tt, "Brand")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	cues(t, before, sound.Select)
}

func TestWellOpens(t *testing.T) {
	value := style.RGB(10, 120, 200)
	tt := uitest.Open(t, func() { ColorWell("Accent", &value) }, 500, 600)
	before := baseline()
	click(t, tt, "Accent")
	find(t, tt, "Hex")
	cues(t, before, sound.Open)
	settles(t, tt, "ColorWell")
}

func TestHexField(t *testing.T) {
	value := style.RGB(255, 0, 0)
	tt := uitest.Open(t, func() { HexField("Hex color", &value, HexFieldOptions{}) }, 500, 200)
	before := baseline()
	click(t, tt, "Hex color")
	retype(tt, "#00ff0080")
	if value != style.RGBA(0, 255, 0, 128.0/255) {
		t.Errorf("value %v", value)
	}
	cues(t, before, sound.Tick)
	retype(tt, "#zz")
	if !tt.HasText("Use #RGB, #RRGGBB or #RRGGBBAA") || value.G != 255 {
		t.Errorf("bad hex: value %v, texts %q", value, tt.Texts())
	}
}

func TestRGBFields(t *testing.T) {
	value := style.RGB(10, 20, 30)
	tt := uitest.Open(t, func() { RGBFields("Color", &value, RGBFieldsOptions{}) }, 600, 200)
	before := baseline()
	click(t, tt, "R")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if value != style.RGB(11, 20, 30) {
		t.Errorf("value %v", value)
	}
	cues(t, before, sound.Tick)
}

// 灰色没有可回算的色相，镜像轮询后仍须保留用户的色相并在恢复饱和度时使用它。
func TestHSLFieldsKeepHue(t *testing.T) {
	value := style.RGB(0, 128, 255)
	tt := uitest.Open(t, func() { HSLFields("Color", &value, HSLFieldsOptions{}) }, 600, 200)
	click(t, tt, "S")
	retype(tt, "0")
	if value.R != value.G || value.G != value.B {
		t.Fatalf("saturation 0 is not gray: %v", value)
	}
	gray := value
	tt.Advance(100 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleTextField, "H")
	if !ok || math.Abs(info.Now-210) > 1 || value != gray {
		t.Errorf("轮询后灰色=%v 色相=%v 存在=%v", value, info.Now, ok)
	}
	retype(tt, "100")
	if h, _, _ := hsl(value); math.Abs(h-210) > 2 {
		t.Errorf("hue lost through gray: %v (hue %v)", value, h)
	}
}

// 越界色度不能被合成颜色的 sRGB 回读值磨掉，轮询后仍须显示输入的 0.37。
func TestOklchFieldsGamut(t *testing.T) {
	value := style.RGB(0, 128, 255)
	tt := uitest.Open(t, func() { OklchFields("Color", &value, OklchFieldsOptions{}) }, 600, 200)
	note := "Outside sRGB; most screens show the nearest color"
	if tt.HasText(note) {
		t.Fatal("an sRGB color shows the gamut note")
	}
	click(t, tt, "C")
	retype(tt, "0.37")
	chosen := value
	tt.Advance(100 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleTextField, "C")
	if !ok || math.Abs(info.Now-0.37) > 1e-9 || value != chosen {
		t.Errorf("轮询后颜色=%v 色度=%v 存在=%v", value, info.Now, ok)
	}
	if !tt.HasText(note) {
		t.Errorf("chroma 0.37 shows no note: %q", tt.Texts())
	}
}

func TestHueRing(t *testing.T) {
	hue, changed := 0.0, 0
	tt := uitest.Open(t, func() {
		HueRing("Hue", &hue).OnChange(func() { changed++ })
	}, 300, 300)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	for range 16 {
		tt.Key(0, ui.KeyRight)
	}
	tt.Frame()
	if hue != 16 || changed == 0 {
		t.Errorf("keys: hue %v, changed %d", hue, changed)
	}
	cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 16)...)
	r := find(t, tt, "Hue")
	edge := ui.Point{X: r.X + r.W - 6, Y: r.Y + r.H/2}
	tt.Press(edge, 0)
	tt.Frame()
	tt.Release(edge)
	tt.Frame()
	if math.Abs(hue-90) > 3 {
		t.Errorf("press at the right: hue %v", hue)
	}
	panics(t, "hue 360", func() { render(func() { h := 360.0; HueRing("x", &h) }) })
}

func TestShadePadKeepsHue(t *testing.T) {
	value := fromHSV(200, 0.5, 0.5, 255)
	tt := uitest.Open(t, func() { ShadePad("Shade", &value) }, 400, 300)
	r := find(t, tt, "Shade")
	tap := func(fx, fy float32) {
		tt.Press(at(r, fx, fy), 0)
		tt.Frame()
		tt.Release(at(r, fx, fy))
		tt.Frame()
	}
	baseline()
	tap(0.999, 0.001)
	if _, s, v := hsv(value); s < 0.98 || v < 0.98 {
		t.Errorf("top right: %v", value)
	}
	tap(0.001, 0.999)
	tap(0.5, 0.5)
	if h, _, _ := hsv(value); math.Abs(h-200) > 3 {
		t.Errorf("hue after black: %v (%v)", h, value)
	}
	ticks := 0
	for _, q := range sound.Recent() {
		if q == sound.Tick {
			ticks++
		} else if q != sound.Swipe {
			t.Errorf("ShadePad played %v", q)
		}
	}
	if ticks < 2 {
		t.Errorf("%d Ticks for three moves", ticks)
	}
}

func TestAlphaSlider(t *testing.T) {
	value := style.RGB(20, 40, 60)
	tt := uitest.Open(t, func() { AlphaSlider("Opacity", &value) }, 400, 100)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	for range 10 {
		tt.Key(0, ui.KeyLeft)
	}
	tt.Frame()
	if value.A < 229 || value.A > 231 || value.R != 20 {
		t.Errorf("value %v", value)
	}
	cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 10)...)
}

func TestSwatchGrid(t *testing.T) {
	colors := []style.Color{style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(0, 0, 255)}
	value, changed := colors[0], 0
	tt := uitest.Open(t, func() {
		SwatchGrid("Swatches", colors, &value, SwatchGridOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	click(t, tt, "#00FF00")
	if value != colors[1] || changed != 1 {
		t.Errorf("value %v, changed %d", value, changed)
	}
	cues(t, before, sound.Select)
	panics(t, "short names", func() {
		render(func() { SwatchGrid("x", colors, &value, SwatchGridOptions{Names: []string{"a"}}) })
	})
}

// 色块原先只在装配时把颜色换成下标，宿主换色与清空选择不会改变 Checked。
func TestSwatchGridFollowsHost(t *testing.T) {
	colors := []style.Color{style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(0, 0, 255)}
	labels := []string{"Red", "Green", "Blue"}
	value, seen, changed := colors[0], colors[0], 0
	tt := uitest.Open(t, func() {
		SwatchGrid("Swatches", colors, &value, SwatchGridOptions{Names: labels}).OnChange(func() { changed++; seen = value })
	}, 400, 200)
	want := func(color style.Color, notifications int) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 2, Y: 180})
		tt.Advance(2 * time.Second)
		for i, label := range labels {
			info, ok := tt.AccessByRole(ui.RoleRadio, label)
			if !ok || info.Checked != (color == colors[i]) {
				t.Errorf("%s: Checked=%v 存在=%v，期望颜色 %v", label, info.Checked, ok, color)
			}
		}
		if value != color || changed != notifications {
			t.Errorf("宿主=%v 通知=%d，期望 %v/%d", value, changed, color, notifications)
		}
	}
	before := baseline()
	want(colors[0], 0)
	value = colors[2]
	want(colors[2], 0)
	value = style.RGB(10, 20, 30)
	want(value, 0)
	cues(t, before)
	click(t, tt, "Green")
	want(colors[1], 1)
	if seen != colors[1] {
		t.Errorf("通知读到旧颜色 %v", seen)
	}
	value = colors[0]
	want(colors[0], 1)
	click(t, tt, "Blue")
	want(colors[2], 2)
	cues(t, before, sound.Select, sound.Select)
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("未跟踪读数: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("不再运行的效应: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("越界信号写入: %v", got)
	}
}

func TestGradientEditor(t *testing.T) {
	stops := []ui.GradientStop{{Color: style.RGB(255, 0, 0), At: 0}, {Color: style.RGB(0, 0, 255), At: 1}}
	tt := uitest.Open(t, func() { GradientEditor("Fill", &stops, GradientEditorOptions{}) }, 500, 200)
	before := baseline()
	bar := find(t, tt, "Fill")
	tt.ClickAt(ui.Point{X: bar.X + bar.W/2, Y: bar.Y + bar.H/2})
	tt.Frame()
	if len(stops) != 3 || math.Abs(float64(stops[2].At-0.5)) > 0.02 {
		t.Fatalf("stops %v", stops)
	}
	cues(t, before, sound.Pop)
	h := find(t, tt, "Stop at 0%")
	start := ui.Point{X: h.X + h.W/2, Y: h.Y + h.H/2}
	tt.Press(start, 0)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: start.X + bar.W/4*float32(i)/8, Y: start.Y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: start.X + bar.W/4, Y: start.Y})
	tt.Frame()
	if math.Abs(float64(stops[0].At-0.25)) > 0.03 {
		t.Errorf("dragged stop at %v", stops[0].At)
	}
	cues(t, before, sound.Pop, sound.Drop)
	panics(t, "one stop", func() {
		render(func() { GradientEditor("x", &[]ui.GradientStop{{}}, GradientEditorOptions{}) })
	})
}

func TestRecentColors(t *testing.T) {
	a, b := style.RGB(255, 0, 0), style.RGB(0, 0, 255)
	colors := []style.Color{a, b, a}
	value := a
	// 视图只装配一轮：列表换成信号喂进 DynamicOn，新色块才进得来。
	gen := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		ui.DynamicOn(gen.Get, func(int) { RecentColors("Recent", colors, &value, RecentColorsOptions{}) })
	}, 500, 100)
	before := baseline()
	click(t, tt, "#0000FF")
	if value != b {
		t.Errorf("value %v", value)
	}
	cues(t, before, sound.Select)
	colors = append([]style.Color{style.RGB(0, 200, 0)}, colors...)
	gen.Set(1)
	tt.Frame()
	if !framePending(tt) {
		t.Error("the new color did not slide in")
	}
	settles(t, tt, "RecentColors")
	colors = nil
	gen.Set(2)
	tt.Frame()
	if !tt.HasText("No recent colors") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestHarmony(t *testing.T) {
	base := style.RGB(220, 40, 40)
	value := base
	tt := uitest.Open(t, func() { Harmony("Harmony", base, &value, HarmonyOptions{}) }, 500, 300)
	l, ch, h := oklch(base)
	comp := style.Oklch(float32(l), float32(ch), float32(h+180)).SRGB()
	before := baseline()
	click(t, tt, hexOf(comp))
	if value != comp {
		t.Errorf("value %v, want %v", value, comp)
	}
	if ch2, h2 := func() (float64, float64) { _, c2, hh := oklch(comp); return c2, hh }(); math.Abs(math.Mod(h2-h+360, 360)-180) > 6 || ch2 < 0.05 {
		t.Errorf("complement hue %v from %v", h2, h)
	}
	cues(t, before, sound.Select)
}

func TestEyedropper(t *testing.T) {
	colors := []style.Color{style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(0, 0, 255), style.RGB(0, 0, 0)}
	value := colors[0]
	tt := uitest.Open(t, func() { Eyedropper("Strip", colors, &value) }, 600, 200)
	r := find(t, tt, "Strip")
	before := baseline()
	tt.ClickAt(at(r, 0.6, 0.5))
	tt.Frame()
	if value != colors[2] {
		t.Errorf("click at 60%%: %v", value)
	}
	cues(t, before, sound.Pop)
}

// outside fails when anything is painted outside s's box.
func outside(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	r := find(t, tt, s)
	img := tt.Image()
	bg := img.RGBAAt(0, 0)
	for y := int(r.Y) - 3; y < int(r.Y+r.H)+3; y++ {
		for _, x := range []int{int(r.X) - 2, int(r.X) - 1, int(r.X + r.W), int(r.X+r.W) + 1} {
			if img.RGBAAt(x, y) != bg {
				t.Errorf("%s paints outside its box at %d,%d", s, x, y)
				return
			}
		}
	}
}

func TestPaintStaysInside(t *testing.T) {
	hue := 90.0
	tt := uitest.Open(t, func() { ui.Box().Style(style.Padding(20)).Children(func() { HueRing("Hue", &hue) }) }, 300, 300)
	settles(t, tt, "HueRing")
	outside(t, tt, "Hue")
	value := style.RGB(20, 40, 60)
	ta := uitest.Open(t, func() {
		ui.Box().Style(style.Padding(20)).Children(func() { AlphaSlider("Opacity", &value) })
	}, 400, 100)
	settles(t, ta, "AlphaSlider")
	outside(t, ta, "Opacity")
	stops := []ui.GradientStop{{Color: style.RGB(255, 0, 0), At: 0}, {Color: style.RGB(0, 0, 255), At: 1}}
	tg := uitest.Open(t, func() {
		ui.Box().Style(style.Padding(20)).Children(func() { GradientEditor("Fill", &stops, GradientEditorOptions{}) })
	}, 500, 200)
	settles(t, tg, "GradientEditor")
	root, first, last := find(t, tg, "Fill"), find(t, tg, "Stop at 0%"), find(t, tg, "Stop at 100%")
	if first.X < root.X-1 || last.X+last.W > root.X+root.W+first.W+1 {
		t.Errorf("handles %v and %v hang outside the bar %v", first, last, root)
	}
}

// Eyedropper keeps its place after the pointer leaves, and the keys pick from there.
func TestEyedropperKeys(t *testing.T) {
	colors := []style.Color{style.RGB(255, 0, 0), style.RGB(0, 255, 0), style.RGB(0, 0, 255), style.RGB(0, 0, 0)}
	value := colors[0]
	tt := uitest.Open(t, func() { Eyedropper("Strip", colors, &value) }, 600, 200)
	r := find(t, tt, "Strip")
	// 悬到最右一格再离开：选中格停在原处，方向键从那里往回走。
	tt.MoveTo(at(r, 0.9, 0.5))
	tt.MoveTo(ui.Point{X: r.X, Y: r.Y + r.H + 60})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != colors[1] {
		t.Errorf("after hover and two lefts picked %v", value)
	}
}

// ShadePad keeps the hue the pointer is not on.
func TestShadePadHueHolds(t *testing.T) {
	value := style.RGB(0, 170, 255)
	tt := uitest.Open(t, func() { ShadePad("Shade", &value) }, 400, 300)
	r := find(t, tt, "Shade")
	tap := func(s, v float32) {
		tt.Press(at(r, s, 1-v), 0)
		tt.Frame()
		tt.Release(at(r, s, 1-v))
		tt.Frame()
	}
	h0, _, _ := hsv(value)
	tap(0.01, 0.5)
	tap(0.8, 0.5)
	if h, _, _ := hsv(value); math.Abs(h-h0) > 1.5 {
		t.Errorf("hue drifted from %v to %v", h0, h)
	}
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	cues(t, before, sound.Tick)
}
