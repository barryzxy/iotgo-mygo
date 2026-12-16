package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// dumpRow 数屏上有几行 dump 同时写着这段十六进制与那段正文。只数一头的 contains 不算数：
// 单行时那一行与整帧读数同字，会把读数行也数进去，而「少一行」正是要看出来的一件事。
func dumpRow(tt *ui.Tester, hex, ascii string) int {
	n := 0
	for _, got := range tt.Texts() {
		if strings.Contains(got, hex) && strings.Contains(got, ascii) {
			n++
		}
	}
	return n
}

// 切行、凑宽度与两位一组这些账是会算错的东西，先在纯函数上钉死。
func TestHexDumpHelpers(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"12 34 56", "12 34 56"},
		{"0x0A,0xff", "0A FF"},
		{"12:34\n56", "12 34 56"},
		{"12-34_56", "12 34 56"},
		{"ab", "AB"},
		{"", ""},
		{"--- ;,", ""},
		{"0x", ""},
	} {
		bs, err := parseHexBytes(tc.in)
		if err != nil {
			t.Errorf("parseHexBytes(%q) = %v, want it to parse", tc.in, err)
			continue
		}
		if got := hexAll(bs); got != tc.want {
			t.Errorf("parseHexBytes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// 报错要把已凑齐的字节照样交回：边打字边看 dump 的人要的是「前面这些还对」。
	bs, err := parseHexBytes("12 z")
	if err == nil {
		t.Error("parseHexBytes accepted a letter that is not hex")
	}
	if hexAll(bs) != "12" {
		t.Errorf("the parsed part = %q, want 12", hexAll(bs))
	}
	if _, err := parseHexBytes("12 3"); err == nil {
		t.Error("parseHexBytes accepted half a byte")
	}
	for _, tc := range []struct{ in, want int }{
		{-1, 16}, {0, 16}, {1, 8}, {8, 8}, {9, 16}, {16, 16}, {17, 24}, {24, 24}, {25, 32},
	} {
		if got := dumpColumns(tc.in); got != tc.want {
			t.Errorf("dumpColumns(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 正文那栏从这个数后面起笔，所以它必须跟着列数走，否则窄面板里栏位错开。
	if dumpWidth(16) != 50 || dumpWidth(8) != 25 {
		t.Errorf("dumpWidth = %d and %d, want 50 and 25", dumpWidth(16), dumpWidth(8))
	}
	if dumpWidth(0) != dumpWidth(16) {
		t.Error("the default columns do not agree with 16")
	}
	full := make([]byte, 16)
	for i := range full {
		full[i] = byte(i)
	}
	rows := dumpRows(full, 16)
	if len(rows) != 1 {
		t.Fatalf("dumpRows(16 bytes, 16) = %d rows, want 1", len(rows))
	}
	if want := "00 01 02 03 04 05 06 07  08 09 0A 0B 0C 0D 0E 0F"; rows[0].Hex != want {
		t.Errorf("hex = %q, want %q with the group gap", rows[0].Hex, want)
	}
	if rows[0].ASCII != strings.Repeat(".", 16) {
		t.Errorf("ascii = %q, want a dot per control byte", rows[0].ASCII)
	}
	// 最后一行短也要照画，偏移接着上一行数。
	tail := dumpRows(append(full, 0xFF), 16)
	if len(tail) != 2 || tail[1].Off != 16 || tail[1].Hex != "FF" {
		t.Errorf("the short row = %+v, want offset 16 holding FF", tail)
	}
	if len(dumpRows(nil, 16)) != 0 {
		t.Error("no bytes still produced a row")
	}
	for _, tc := range []struct {
		b    byte
		want string
	}{
		{0x00, "."}, {0x1f, "."}, {0x20, " "}, {0x41, "A"}, {0x7e, "~"}, {0x7f, "."}, {0xff, "."},
	} {
		if got := asciiByte(tc.b); got != tc.want {
			t.Errorf("asciiByte(%02X) = %q, want %q", tc.b, got, tc.want)
		}
	}
	if got := asciiRun([]byte("AB\x00")); got != "AB." {
		t.Errorf("asciiRun = %q, want AB.", got)
	}
	// 抄出去的整帧要能贴回本件，不然那颗钮只是看着有用。
	if _, err := parseHexBytes(hexAll(full)); err != nil {
		t.Errorf("the frame text will not parse back: %v", err)
	}
}

// 一屏 dump 说的是同一份数：行、偏移、三行读数与剪贴板都得跟着输入框走。
func TestHexDumpTool(t *testing.T) {
	text := "48 65 6c 6c 6f 0a ff"
	tt := ui.NewTester(func() { HexDumpTool("hex", &text, HexDumpToolOptions{}) }, 560, 480)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "0000")
	if got := dumpRow(tt, "48 65 6C 6C 6F 0A FF", "Hello.."); got != 1 {
		t.Errorf("the row shows %d times, want once", got)
	}
	// 还没打错字，那句报错不该占着一行。
	missing(t, tt, "not a hex byte string")
	// 每行抄走的只有那几位字节——整行带着正文粘回来是解不开的。
	click(t, tt, "0000 Copy")
	if got := tt.Clipboard(); got != "48 65 6C 6C 6F 0A FF" {
		t.Errorf("clipboard = %q, want the row's bytes only", got)
	}
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "7" {
		t.Errorf("byte count = %q, want 7", got)
	}
	click(t, tt, "Frame Copy")
	if got := tt.Clipboard(); got != "48 65 6C 6C 6F 0A FF" {
		t.Errorf("frame = %q, want pairs spaced for pasting back", got)
	}
	click(t, tt, "ASCII Copy")
	if got := tt.Clipboard(); got != "Hello.." {
		t.Errorf("ascii = %q, want the printable run", got)
	}
	// 打完一串，宿主那份跟着换；这里没有别的事件替它重写。
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("41 42 43")
	tt.Frame()
	if text != "41 42 43" {
		t.Errorf("host string = %q, want what was typed", text)
	}
	tt.Advance(100 * time.Millisecond)
	if got := dumpRow(tt, "41 42 43", "ABC"); got != 1 {
		t.Errorf("after typing the dump shows %d rows, want the new one", got)
	}
	// 打错字要报，但已解开的行不许整屏空掉。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("48 zz")
	tt.Frame()
	find(t, tt, "not a hex byte string")
	if got := dumpRow(tt, "48", "H"); got != 1 {
		t.Errorf("the parsed row shows %d times, want it kept while the tail is bad", got)
	}
	// 一个字节都抠不出来才换成那句空话。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	tt.Frame()
	find(t, tt, "Nothing to dump yet")
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("41 42 43")
	tt.Frame()
	missing(t, tt, "Nothing to dump yet")
	// 宿主从别处改了那串：镜像要在下一轮把屏重写一遍。
	text = "de ad be ef"
	tt.Advance(100 * time.Millisecond)
	if got := dumpRow(tt, "DE AD BE EF", "...."); got != 1 {
		t.Errorf("after the host moved the string the row shows %d times, want once", got)
	}
}

// 列数收到 8：行数翻倍，偏移照着一行八位地数。
func TestHexDumpToolColumns(t *testing.T) {
	text := "00 01 02 03 04 05 06 07 08 09 0a 0b 0c 0d 0e 0f ff"
	tt := ui.NewTester(func() {
		HexDumpTool("h8", &text, HexDumpToolOptions{Columns: 8, Copy: "Take", Empty: "Nothing"})
	}, 560, 480)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "0000")
	find(t, tt, "0008")
	find(t, tt, "0010")
	if got := dumpRow(tt, "00 01 02 03 04 05 06 07", "........"); got != 1 {
		t.Errorf("the first row shows %d times, want it split by 8", got)
	}
	click(t, tt, "0008 Take")
	if got := tt.Clipboard(); got != "08 09 0A 0B 0C 0D 0E 0F" {
		t.Errorf("clipboard = %q, want the second row", got)
	}
	// 抄走的那行也要能贴回来。
	if _, err := parseHexBytes(tt.Clipboard()); err != nil {
		t.Errorf("the row text will not parse back: %v", err)
	}
	// 宿主给了别的说法，那句默认空话就不该出现。
	missing(t, tt, "Nothing")
	// 默认 16 列时同一份字节只两行，且第八位后面多一道组间空。
	wide := ui.NewTester(func() { HexDumpTool("h16", &text, HexDumpToolOptions{}) }, 720, 480)
	wide.Advance(300 * time.Millisecond)
	find(t, wide, "0010")
	missing(t, wide, "0008")
	if got := dumpRow(wide, "07  08", "...."); got != 1 {
		t.Errorf("the sixteen-wide row shows the group gap %d times, want once", got)
	}
}

// 没给宿主那串字，就装不出一个认得的工具。
func TestHexDumpToolNeeds(t *testing.T) {
	text := "00"
	panics(t, "no label", func() { render(func() { HexDumpTool("", &text, HexDumpToolOptions{}) }) })
	panics(t, "no string", func() { render(func() { HexDumpTool("hex", nil, HexDumpToolOptions{}) }) })
}
