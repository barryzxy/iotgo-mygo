package tmaitools

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 认写法上会算歪的那几处：三位要按 ×17 展开、# 可以省、第八对才是 alpha，
// rgb() 的三色与那一个比例各有各的越界判据。颜色名与百分数一律不认——
// 那两类要各自的上下文才解得开，在这里猜就是造第二个真相。
func TestParseColor(t *testing.T) {
	for _, tc := range []struct {
		in         string
		r, g, b, a uint8
	}{
		{"#FF8800", 255, 136, 0, 255},
		{"#f80", 255, 136, 0, 255},
		{"f80", 255, 136, 0, 255},
		{"  #FF880080  ", 255, 136, 0, 128},
		{"#f808", 255, 136, 0, 136},
		{"rgb(0, 255, 128)", 0, 255, 128, 255},
		{"RGB(1,2,3)", 1, 2, 3, 255},
		{"rgba(255, 136, 0, 0.5)", 255, 136, 0, 128},
		{"rgba(0, 0, 0, 1)", 0, 0, 0, 255},
		{"rgba(0, 0, 0, 0)", 0, 0, 0, 0},
	} {
		got, err := parseColor(tc.in)
		if err != nil {
			t.Errorf("parseColor(%q): %v", tc.in, err)
			continue
		}
		if got.R != tc.r || got.G != tc.g || got.B != tc.b || got.A != tc.a {
			t.Errorf("parseColor(%q) = #%02X%02X%02X%02X, want #%02X%02X%02X%02X",
				tc.in, got.R, got.G, got.B, got.A, tc.r, tc.g, tc.b, tc.a)
		}
	}
	for _, bad := range []string{
		"", "red", "#GG0000", "#12", "#12345",
		"rgb(256, 0, 0)", "rgb(-1, 0, 0)", "rgb(1, 2)", "rgb(1, 2, 3", "rgb(a, 0, 0)",
		"rgba(0, 0, 0, 2)", "rgba(0, 0, 0, x)", "rgba(0, 0)",
	} {
		if got, err := parseColor(bad); err == nil {
			t.Errorf("parseColor(%q) = #%02X%02X%02X%02X, want an error", bad, got.R, got.G, got.B, got.A)
		}
	}
}

// 五份读数的写法各有一句要紧的话：大写、补零、透明才多出来那一对、
// 不透明时那句 css 不多写一个 1、色相在红比蓝长时是负数得绕回 0–360。
func TestColorReadings(t *testing.T) {
	for _, tc := range []struct {
		c          s.Color
		hex, rgb   string
		css, hsl   string
		lum, alpha string
	}{
		{s.RGB(255, 136, 0), "#FF8800", "255, 136, 0", "rgb(255, 136, 0)", "32°, 100%, 50%", "0.389", "1"},
		{s.RGB(0, 0, 0), "#000000", "0, 0, 0", "rgb(0, 0, 0)", "0°, 0%, 0%", "0.000", "1"},
		{s.RGB(255, 255, 255), "#FFFFFF", "255, 255, 255", "rgb(255, 255, 255)", "0°, 0%, 100%", "1.000", "1"},
		// 灰色没有色相也没有饱和度，那两位落在 0 上，与 CSS 的写法一致。
		{s.RGB(128, 128, 128), "#808080", "128, 128, 128", "rgb(128, 128, 128)", "0°, 0%, 50%", "0.216", "1"},
		// 红比蓝长：标准算法在这里给出负色相，绕回来才是 330°。
		{s.RGB(255, 0, 128), "#FF0080", "255, 0, 128", "rgb(255, 0, 128)", "330°, 100%, 50%", "0.228", "1"},
		{s.RGB(0, 128, 255), "#0080FF", "0, 128, 255", "rgb(0, 128, 255)", "210°, 100%, 50%", "0.227", "1"},
		{s.RGB(1, 2, 3), "#010203", "1, 2, 3", "rgb(1, 2, 3)", "210°, 50%, 1%", "0.001", "1"},
		// 带透明才补第八位、才写 rgba()：不透明时多那一个 1 会在 diff 里留下无关的一行。
		{s.RGBA(255, 136, 0, 0.5), "#FF880080", "255, 136, 0", "rgba(255, 136, 0, 0.502)", "32°, 100%, 50%", "0.389", "0.502"},
		{s.RGBA(9, 9, 9, 0.2), "#09090933", "9, 9, 9", "rgba(9, 9, 9, 0.2)", "0°, 0%, 4%", "0.003", "0.2"},
	} {
		if got := colorHex(tc.c); got != tc.hex {
			t.Errorf("colorHex(%s) = %q, want %q", tc.hex, got, tc.hex)
		}
		if got := colorRGB(tc.c); got != tc.rgb {
			t.Errorf("colorRGB(%s) = %q, want %q", tc.hex, got, tc.rgb)
		}
		if got := colorCSS(tc.c); got != tc.css {
			t.Errorf("colorCSS(%s) = %q, want %q", tc.hex, got, tc.css)
		}
		if got := colorHSL(tc.c); got != tc.hsl {
			t.Errorf("colorHSL(%s) = %q, want %q", tc.hex, got, tc.hsl)
		}
		if got := colorLumText(tc.c); got != tc.lum {
			t.Errorf("colorLumText(%s) = %q, want %q", tc.hex, got, tc.lum)
		}
		if got := alphaText(tc.c.A); got != tc.alpha {
			t.Errorf("alphaText(%s) = %q, want %q", tc.hex, got, tc.alpha)
		}
	}
	// 黑白两端是反伽马那条折线的界，跨过 0.04045 就走幂——亮度得单调才行。
	if black, white := colorLuminance(s.RGB(0, 0, 0)), colorLuminance(s.RGB(255, 255, 255)); !(black < 0.001 && white > 0.999) {
		t.Errorf("luminance(white) = %v, luminance(black) = %v, want them at the two ends", white, black)
	}
}

// 一处输入五处读数：敲进去的那串要归成规范形态交给宿主，读数是现算的、不写回宿主，
// 而打错了一串既不能改宿主也不能把上一份色抹成黑。
func TestColorTool(t *testing.T) {
	col := s.RGB(255, 136, 0)
	tt := ui.NewTester(func() {
		ColorTool("color", &col, ColorToolOptions{Hint: "Accepts #hex and rgb()."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "#FF8800")
	find(t, tt, "32°, 100%, 50%")
	find(t, tt, "rgb(255, 136, 0)")
	find(t, tt, "0.389")
	find(t, tt, "Accepts #hex and rgb().")
	// 色块上没有字，那一句无障碍名是它唯一的名字，且得带上当前那串色。
	find(t, tt, "Color #FF8800")
	// 不透明时那一行 Alpha 不占地方。
	missing(t, tt, "Alpha")
	// 每颗钮抄的正是它那一行，抄错行就等于没抄。
	click(t, tt, "HSL Copy")
	if got := tt.Clipboard(); got != "32°, 100%, 50%" {
		t.Errorf("clipboard = %q, want the HSL reading", got)
	}
	click(t, tt, "Hex Copy")
	if got := tt.Clipboard(); got != "#FF8800" {
		t.Errorf("clipboard = %q, want the hex reading", got)
	}
	// 简写要归成六位再交回宿主：读数和复制用的得是同一个颜色。
	click(t, tt, "Hex or rgb()")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#0f0")
	tt.Frame()
	if got := colorHex(col); got != "#00FF00" {
		t.Errorf("host color = %s, want #00FF00", got)
	}
	find(t, tt, "0, 255, 0")
	find(t, tt, "120°, 100%, 50%")
	// 打歪了的那串：报一句，且不许动宿主——把人正在看的色抹成黑是最坏的答案。
	click(t, tt, "Hex or rgb()")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zzz")
	tt.Frame()
	find(t, tt, "not a color I can read")
	if got := colorHex(col); got != "#00FF00" {
		t.Errorf("host color = %s after a bad draft, want it left alone", got)
	}
	// 色块仍停在上一份认得的色，而不是跟着那串字突然黑给你看。
	find(t, tt, "Color #00FF00")
	// 改回一句写得通的，报错就该自己收掉。
	click(t, tt, "Hex or rgb()")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("rgba(9, 9, 9, 0.2)")
	tt.Frame()
	missing(t, tt, "not a color I can read")
	// 透明了一行 Alpha 才出来，它抄的是那一位小数而不是 0–255 那一个数。
	find(t, tt, "Alpha")
	find(t, tt, "0.2")
	click(t, tt, "Alpha Copy")
	if got := tt.Clipboard(); got != "0.2" {
		t.Errorf("clipboard = %q, want the alpha reading", got)
	}
	// 宿主在别处换了色，五份读数与色块都要跟上（面板不许只认自己框里的那串字）。
	col = s.RGB(1, 2, 3)
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "#010203")
	missing(t, tt, "Color #09090933")
	// 读数写不回宿主：这一件改色只有框里那一条路。
	if got := colorHex(col); got != "#010203" {
		t.Errorf("host color = %s, want the readings not to write back", got)
	}
}

// 五行的标签、色块的名字与那颗钮的字都归宿主；没给说明就不摆说明。
func TestColorToolWords(t *testing.T) {
	col := s.RGB(255, 136, 0)
	tt := ui.NewTester(func() {
		ColorTool("colorw", &col, ColorToolOptions{
			Input:  "Color value",
			Swatch: "Current",
			HSL:    "Hue",
			Copy:   "Grab",
		})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Color value")
	missing(t, tt, "Hex or rgb()")
	find(t, tt, "Current #FF8800")
	missing(t, tt, "Color #FF8800")
	// 被换掉的那一行按新名字找得到，其余四行仍是默认那几个字。
	find(t, tt, "Hex")
	click(t, tt, "Hue Grab")
	if got := tt.Clipboard(); got != "32°, 100%, 50%" {
		t.Errorf("clipboard = %q, want the HSL reading", got)
	}
	// Copy 是五行共用的那颗钮的字，换掉它以后没有一行还叫「Copy」。
	click(t, tt, "RGB Grab")
	if got := tt.Clipboard(); got != "255, 136, 0" {
		t.Errorf("clipboard = %q, want the RGB reading", got)
	}
	missing(t, tt, "RGB Copy")
}

// 没给标签或没给绑定，就装不出一个能改的色值面板。
func TestColorToolNeeds(t *testing.T) {
	col := s.RGB(0, 0, 0)
	panics(t, "no label", func() {
		render(func() { ColorTool("", &col, ColorToolOptions{}) })
	})
	panics(t, "no color", func() {
		render(func() { ColorTool("color", nil, ColorToolOptions{}) })
	})
}
