package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
)

// 版本号是库不回的东西，只能由边长反推：第 v 版是 4v+17 个模块。
// 这条式子错一个常数，面板就会指着 25 个模块说它是第一版，而人按第一版去印。
func TestQRToolMath(t *testing.T) {
	if len(qrLevels) != len(qrLevelNames) {
		t.Errorf("levels and names are %d/%d apart", len(qrLevels), len(qrLevelNames))
	}
	// 档位换的是「库常量的哪一个」，不是编号相等：库改了顺序也要照旧。
	for _, tc := range []struct{ got, want qr.Level }{
		{qrLevelAt(qrLevelL), qr.L},
		{qrLevelAt(qrLevelM), qr.M},
		{qrLevelAt(qrLevelQ), qr.Q},
		{qrLevelAt(qrLevelH), qr.H},
		{qrLevelAt(77), qr.L},
	} {
		if tc.got != tc.want {
			t.Errorf("qrLevelAt = %v, want %v", tc.got, tc.want)
		}
	}
	// 越界的档位钳回第一档，与 picker 的 indexOf 同一口径。
	if qrLevelClamp(-3) != qrLevelL || qrLevelClamp(9) != qrLevelL || qrLevelClamp(qrLevelQ) != qrLevelQ {
		t.Errorf("clamp = %d/%d/%d, want 0/0/2", qrLevelClamp(-3), qrLevelClamp(9), qrLevelClamp(qrLevelQ))
	}
	// 每模块几像素由整张图的宽度倒推：小版本占满面板才扫得动，大版本不许画到屏外。
	for _, tc := range []struct{ modules, want int }{
		{21, 8}, {45, 4}, {57, 4}, {61, 3}, {177, 2},
	} {
		if got := qrScale(tc.modules); got != tc.want {
			t.Errorf("qrScale(%d) = %d, want %d", tc.modules, got, tc.want)
		}
		if got := qrScale(tc.modules); got < 2 {
			t.Errorf("qrScale(%d) = %d, want at least two pixels a module", tc.modules, got)
		}
	}
	// 同一串字，档位越高越挤：L 装得下的一版，H 要三版。
	for _, tc := range []struct {
		level            int
		modules, version int
	}{
		{qrLevelL, 21, 1},
		{qrLevelM, 25, 2},
		{qrLevelQ, 25, 2},
		{qrLevelH, 29, 3},
	} {
		plate, err := qrEncode("Hello, toolbox!", tc.level)
		if err != nil {
			t.Fatalf("level %d: %v", tc.level, err)
		}
		if plate.modules != tc.modules || plate.version != tc.version {
			t.Errorf("level %d = %d modules (version %d), want %d (version %d)",
				tc.level, plate.modules, plate.version, tc.modules, tc.version)
		}
		if plate.bytes != len("Hello, toolbox!") {
			t.Errorf("bytes = %d, want the text's own length", plate.bytes)
		}
		// 留白是四格：(0,0) 在留白里必是白，往后四格才是定位图案那颗黑块。
		side := (tc.modules + 2*qrMargin) * plate.scale
		if got := plate.img.Bounds().Dx(); got != side {
			t.Errorf("bitmap side = %d, want %d", got, side)
		}
		if qrDark(plate, 0, 0) {
			t.Errorf("the quiet zone at (0,0) is dark, want white")
		}
		if !qrDark(plate, qrMargin*plate.scale, qrMargin*plate.scale) {
			t.Errorf("the first module is white, want the finder pattern's dark block")
		}
		if qrDark(plate, side-1, side-1) {
			t.Errorf("the quiet zone at the far corner is dark, want white")
		}
	}
	// 编不下要报错而不是画一张空的：这一件宁可什么都不画。
	if _, err := qrEncode(strings.Repeat("A", 5000), qrLevelH); err == nil {
		t.Errorf("5000 bytes encoded at H, want it refused")
	}
}

// qrDark 问位图上那一个像素是不是黑的。
func qrDark(p *qrPlate, x, y int) bool {
	r, _, _, _ := p.img.At(x, y).RGBA()
	return r < 0x8000
}

// 面板要钉的是「图与三行数出自同一次编码」：换了档，模块数与版本必须一起跳，
// 而文本格里的原话一个字都不该被改掉。
func TestQRTool(t *testing.T) {
	text, level := "Hello, toolbox!", qrLevelL
	tt := ui.NewTester(func() {
		QRTool("qr", &text, &level, QRToolOptions{Hint: "Print it at least 2 cm across."})
	}, 560, 760)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "QR code")
	find(t, tt, "Print it at least 2 cm across.")
	click(t, tt, "Version Copy")
	if got := tt.Clipboard(); got != "1" {
		t.Errorf("version = %q, want 1", got)
	}
	click(t, tt, "Modules Copy")
	if got := tt.Clipboard(); got != "21 × 21" {
		t.Errorf("modules = %q, want 21 × 21", got)
	}
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "15" {
		t.Errorf("bytes = %q, want the typed length", got)
	}
	// 换到 H：三版、29 个模块，且档位写回宿主。
	click(t, tt, "H")
	click(t, tt, "Version Copy")
	if got := tt.Clipboard(); got != "3" {
		t.Errorf("version at H = %q, want 3", got)
	}
	click(t, tt, "Modules Copy")
	if got := tt.Clipboard(); got != "29 × 29" {
		t.Errorf("modules at H = %q, want 29 × 29", got)
	}
	if level != qrLevelH {
		t.Errorf("host level = %d, want it moved to H", level)
	}
	if text != "Hello, toolbox!" {
		t.Errorf("host text = %q, want it kept as typed", text)
	}
	// 换文本：字节数跟着走，图也重编（26 个字符在 H 档要第四版、33 个模块）。
	click(t, tt, "Text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("https://example.com/p/1234")
	tt.Frame()
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "26" {
		t.Errorf("bytes = %q, want 26", got)
	}
	click(t, tt, "Version Copy")
	if got := tt.Clipboard(); got != "4" {
		t.Errorf("version = %q, want 4 for the longer text at H", got)
	}
	click(t, tt, "Modules Copy")
	if got := tt.Clipboard(); got != "33 × 33" {
		t.Errorf("modules = %q, want 33 × 33", got)
	}
	if text != "https://example.com/p/1234" {
		t.Errorf("host text = %q, want the typed string", text)
	}
	// 空着那一格：图与读数一起撤，别留一块白斑骗人去扫。
	text = ""
	tt.Advance(100 * time.Millisecond)
	missing(t, tt, "Version Copy")
	missing(t, tt, "QR code")
	// 装不下的那一串：报一句「这档装不住」，而不是画一张别的码。
	text = strings.Repeat("A", 5000)
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "too long to encode at that level")
	missing(t, tt, "Version Copy")
}

// 缺 label 或漏绑指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不画。
// 越界的档位要在装配时就钳回档位表里，否则那一排的高亮会谁都不亮。
func TestQRToolGuards(t *testing.T) {
	text, level := "abc", qrLevelL
	panics(t, "QRTool without a label", func() {
		render(func() { QRTool("", &text, &level, QRToolOptions{}) })
	})
	panics(t, "QRTool without a text pointer", func() {
		render(func() { QRTool("qr", nil, &level, QRToolOptions{}) })
	})
	panics(t, "QRTool without a level pointer", func() {
		render(func() { QRTool("qr", &text, nil, QRToolOptions{}) })
	})
	// 档位越界：钳回 L，于是那排高亮与算出来的图是同一档。
	level = 9
	tt := ui.NewTester(func() { QRTool("qr2", &text, &level, QRToolOptions{}) }, 560, 760)
	tt.Advance(300 * time.Millisecond)
	if level != qrLevelL {
		t.Errorf("host level = %d, want it clamped back to L", level)
	}
	click(t, tt, "Modules Copy")
	if got := tt.Clipboard(); got != "21 × 21" {
		t.Errorf("modules = %q, want the L answer", got)
	}
	// 没给提示就不占那一行。
	missing(t, tt, "Print it at least 2 cm across.")
}
