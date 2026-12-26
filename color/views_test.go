package color

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 十六进制字段原先只读起始颜色；宿主换色应更新输入，但不能抹掉尚未提交的非法草稿。
func TestHexFieldFollowsHost(t *testing.T) {
	value, seen, changed := s.RGB(10, 20, 30), s.Color{}, 0
	tt := uitest.Open(t, func() {
		HexField("Hex color", &value, HexFieldOptions{}).OnChange(func() { changed++; seen = value })
	}, 500, 200)
	before := baseline()
	want := func(text string, color s.Color, notifications int) {
		t.Helper()
		tt.Advance(100 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RoleTextField, "Hex color")
		if !ok || info.Value != text || value != color || changed != notifications {
			t.Errorf("文本=%q 存在=%v 颜色=%v 通知=%d，期望 %q/%v/%d", info.Value, ok, value, changed, text, color, notifications)
		}
	}
	want("#0A141E", value, 0)
	value = s.RGBA(40, 50, 60, 0.5)
	want(hexOf(value), value, 0)
	click(t, tt, "Hex color")
	retype(tt, "#zz")
	want("#zz", value, 0)
	cues(t, before)
	value = s.RGB(70, 80, 90)
	want(hexOf(value), value, 0)
	retype(tt, "#00ff0080")
	want("#00ff0080", s.RGBA(0, 255, 0, 128.0/255), 1)
	if seen != value {
		t.Errorf("通知读到旧颜色 %v，宿主为 %v", seen, value)
	}
	cues(t, before, sound.Tick)
	colorDiagnostics(t, tt)
}

// 三格字段原先没有接回宿主换色；外写必须刷新数字且静默，键盘编辑须当场写回新颜色。
func TestColorFieldsFollowHost(t *testing.T) {
	cases := []struct {
		name  string
		view  func(*s.Color) ui.Element
		names [3]string
		split func(s.Color) [3]float64
	}{
		{"RGB", func(v *s.Color) ui.Element { return RGBFields("Color", v, RGBFieldsOptions{}) }, [3]string{"R", "G", "B"},
			func(v s.Color) [3]float64 { return [3]float64{float64(v.R), float64(v.G), float64(v.B)} }},
		{"HSL", func(v *s.Color) ui.Element { return HSLFields("Color", v, HSLFieldsOptions{}) }, [3]string{"H", "S", "L"},
			func(v s.Color) [3]float64 { h, sat, l := hsl(v); return [3]float64{h, sat * 100, l * 100} }},
		{"Oklch", func(v *s.Color) ui.Element { return OklchFields("Color", v, OklchFieldsOptions{}) }, [3]string{"L", "C", "H"},
			func(v s.Color) [3]float64 { l, ch, h := oklch(v); return [3]float64{l * 100, ch, h} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			initial := s.RGB(10, 20, 30)
			value, seen, changed := initial, s.Color{}, 0
			before := baseline()
			tt := uitest.Open(t, func() { tc.view(&value).OnChange(func() { changed++; seen = value }) }, 600, 240)
			want := func(color s.Color) {
				t.Helper()
				tt.Advance(100 * time.Millisecond)
				for i, number := range tc.split(color) {
					// 显示遵从每格步长的小数位，不能因此改写原始颜色。
					scale := 1.0
					if tc.name == "Oklch" && i == 1 {
						scale = 1000
					}
					number = math.Round(number*scale) / scale
					info, ok := tt.AccessByRole(ui.RoleTextField, tc.names[i])
					if !ok || math.Abs(info.Now-number) > 1e-9 {
						t.Errorf("%s 数字=%v 存在=%v，期望 %v", tc.names[i], info.Now, ok, number)
					}
				}
				if value != color || changed != 0 {
					t.Errorf("外写颜色=%v 通知=%d，期望 %v/0", value, changed, color)
				}
			}
			want(initial)
			value = s.RGBA(40, 100, 180, 0.5)
			want(value)
			value = s.RGB(180, 90, 40)
			want(value)
			cues(t, before)
			was := value
			click(t, tt, tc.names[0])
			tt.Key(0, ui.KeyUp)
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			if value == was || changed != 1 || seen != value {
				t.Errorf("编辑颜色=%v 通知=%d 回调读数=%v，原色=%v", value, changed, seen, was)
			}
			cues(t, before, sound.Tick)
			colorDiagnostics(t, tt)
		})
	}
}

// 取色按钮原先只显示初始颜色；打开期间的宿主换色也须跟随，关闭不能冒充用户选择。
func TestColorButtonsFollowHost(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func(string, *s.Color) ui.Element
		open []sound.Cue
	}{{"Picker", ColorPicker, nil}, {"Well", ColorWell, []sound.Cue{sound.Open}}} {
		t.Run(tc.name, func(t *testing.T) {
			value, seen, changed := s.RGB(10, 20, 30), s.Color{}, 0
			tt := uitest.Open(t, func() { tc.view("Brand", &value).OnChange(func() { changed++; seen = value }) }, 500, 600)
			before := baseline()
			value = s.RGB(40, 100, 180)
			tt.Advance(100 * time.Millisecond)
			// 色样中心是实色覆盖；这里检查的是换色覆盖，不固定按钮的排版像素。
			r := find(t, tt, "#0A141E")
			px := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
			if px.R != value.R || px.G != value.G || px.B != value.B {
				t.Errorf("关闭时色样=%v，期望 %v", px, value)
			}
			if changed != 0 {
				t.Errorf("关闭时外写发出 %d 次通知", changed)
			}
			cues(t, before)
			click(t, tt, "Brand")
			value = s.RGB(70, 80, 90)
			tt.Advance(100 * time.Millisecond)
			info, ok := tt.AccessByRole(ui.RoleTextField, "Hex")
			parsed, valid := parseHex(info.Value)
			if !ok || !valid || parsed != value {
				t.Errorf("打开时 Hex=%q 存在=%v，期望 %v", info.Value, ok, value)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if changed != 0 {
				t.Errorf("打开时外写发出 %d 次通知", changed)
			}
			cues(t, before, tc.open...)
			click(t, tt, "Brand")
			click(t, tt, "Hex")
			retype(tt, "00FF00")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if value != s.RGB(0, 255, 0) || seen != value || changed != 1 {
				t.Errorf("取色=%v 回调读数=%v 通知=%d", value, seen, changed)
			}
			// 已经改过色也不能把随后宿主覆盖的颜色算成这一轮用户选择。
			value = s.RGB(90, 80, 70)
			tt.Advance(100 * time.Millisecond)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			want := append(append([]sound.Cue{}, tc.open...), tc.open...)
			cues(t, before, want...)
			colorDiagnostics(t, tt)
		})
	}
}

// 最近色原先只在点按时更新选中环；宿主换色或改到列表外也须跟随，外写不能冒充点按。
func TestRecentColorsFollowsHost(t *testing.T) {
	colors := []s.Color{s.RGB(255, 0, 0), s.RGB(0, 255, 0)}
	value, seen, changed := colors[0], s.Color{}, 0
	var accent s.Color
	before := baseline()
	tt := uitest.Open(t, func() {
		accent = ui.Untrack(ui.Current().Theme).Accent
		RecentColors("Recent", colors, &value, RecentColorsOptions{}).OnChange(func() { changed++; seen = value })
	}, 400, 120)
	want := func(color s.Color, notifications int) {
		t.Helper()
		tt.MoveTo(ui.Point{X: 300, Y: 100})
		tt.Advance(2 * time.Second)
		for _, col := range colors {
			r := find(t, tt, hexOf(col))
			// 用色块中段的边线检查选中覆盖，不钉死版式尺寸或圆角。
			p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+1))
			on := close(s.RGB(p.R, p.G, p.B), accent)
			if on != (col == color) {
				t.Errorf("色块 %s 选中=%v 边线=%v，宿主颜色=%v", hexOf(col), on, p, color)
			}
		}
		if value != color || changed != notifications {
			t.Errorf("宿主=%v 通知=%d，期望 %v/%d", value, changed, color, notifications)
		}
	}
	want(value, 0)
	value = colors[1]
	want(value, 0)
	value = s.RGB(40, 50, 60)
	want(value, 0)
	cues(t, before)
	click(t, tt, hexOf(colors[0]))
	want(colors[0], 1)
	if seen != colors[0] {
		t.Errorf("通知读到旧色 %v", seen)
	}
	cues(t, before, sound.Select)
	colorDiagnostics(t, tt)
}

// 回归顺带核实新绑定没有读一次即冻结或越过响应式所有权。
func colorDiagnostics(t *testing.T, tt *ui.Tester) {
	t.Helper()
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

func TestPaletteGrowsLightToDark(t *testing.T) {
	base := s.RGB(40, 110, 220)
	var shades []string
	// 视图只装配一轮：调色板晚一帧才出现 —— s.Enter 要父级上一帧已经布局过，
	// 首帧就摆好的件按 1.0 的口径直接落在静止位。
	shown := ui.NewSignal(false)
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() {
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
	tt := uitest.Open(t, func() { ColorBlind([]s.Color{red}, ColorBlindOptions{}) }, 500, 300)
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
