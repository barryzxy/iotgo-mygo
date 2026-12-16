package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 数那一档会读歪的地方都有讲究：补零的十进制不能当八进制（"027" 是 27 不是坏字），
// 0x／0b／0o 与 U+ 各是一种写法，而超出那 128 个要报回来而不是取模——
// 把 200 折成 72 会让人以为自己在看 ESC 其实看的是 H。
func TestParseAsciiCode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"27", 27},
		{"027", 27},
		{" 27 ", 27},
		{"0", 0},
		{"127", 127},
		{"0x1B", 27},
		{"0x1b", 27},
		{"0b11011", 27},
		{"0o33", 27},
		{"U+001B", 27},
		{"u+001b", 27},
	} {
		got, err := parseAsciiCode(tc.in)
		if err != nil {
			t.Errorf("parseAsciiCode(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseAsciiCode(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"", "abc", "200", "-1", "0x1FF", "1.5"} {
		if got, err := parseAsciiCode(bad); err == nil {
			t.Errorf("parseAsciiCode(%q) = %d, want an error", bad, got)
		}
	}
}

// 字那一档不 trim——空格（32）本身就是要查的那个字；框里显示的 caret 记法要能原样抄回来，
// 否则人不许抄自己看到的那一串；两个字符与第一百二十八号之外各报一句，别混成一句。
func TestParseAsciiChar(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"A", 65},
		{"a", 97},
		{" ", 32},
		{"~", 126},
		{"0", 48},
		{"^", 94},
		{"^G", 7},
		{"^g", 7},
		{"^@", 0},
		{"^_", 31},
		{"^?", 127},
	} {
		got, err := parseAsciiChar(tc.in)
		if err != nil {
			t.Errorf("parseAsciiChar(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseAsciiChar(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, why string }{
		{"", "no character"},
		{"AB", "more than one character"},
		{"é", "beyond ASCII"},
		{"你好", "more than one character"},
		{"^X24", "more than one character"},
	} {
		if _, err := parseAsciiChar(tc.in); err == nil {
			t.Errorf("parseAsciiChar(%q) took it, want %s", tc.in, tc.why)
		} else if want := "tmaitools: " + tc.why; !strings.Contains(err.Error(), want) {
			t.Errorf("parseAsciiChar(%q) = %q, want it to say %q", tc.in, err, want)
		}
	}
}

// 那 33 颗不可打印的有缩写，可打印那一段没有；caret 记法与位串是线路上与终端里的写法。
func TestAsciiReadings(t *testing.T) {
	for _, tc := range []struct {
		code        int
		name, caret string
		bits        string
	}{
		{0, "NUL", "^@", "0000 0000"},
		{7, "BEL", "^G", "0000 0111"},
		{9, "HT", "^I", "0000 1001"},
		{27, "ESC", "^[", "0001 1011"},
		{31, "US", "^_", "0001 1111"},
		{32, "", " ", "0010 0000"},
		{65, "", "A", "0100 0001"},
		{126, "", "~", "0111 1110"},
		{127, "DEL", "^?", "0111 1111"},
	} {
		if got := asciiName(tc.code); got != tc.name {
			t.Errorf("asciiName(%d) = %q, want %q", tc.code, got, tc.name)
		}
		if got := asciiCaret(tc.code); got != tc.caret {
			t.Errorf("asciiCaret(%d) = %q, want %q", tc.code, got, tc.caret)
		}
		if got := asciiBitsText(tc.code); got != tc.bits {
			t.Errorf("asciiBitsText(%d) = %q, want %q", tc.code, got, tc.bits)
		}
		// caret 写得出去就得读得回来，否则框里那一串成了只出不进的字。
		if tc.name != "" {
			if got, err := parseAsciiChar(tc.caret); err != nil || got != tc.code {
				t.Errorf("parseAsciiChar(%q) = %d, %v, want %d", tc.caret, got, err, tc.code)
			}
		}
	}
	// 越界的宿主值退成 NUL、认不得的档位退成第一档：这一件停下来会把整页工具箱带走。
	for _, tc := range []struct{ in, want int }{{-5, 0}, {200, 0}, {127, 127}, {7, 7}} {
		if got := asciiCodeClamp(tc.in); got != tc.want {
			t.Errorf("asciiCodeClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{{asciiByChar, asciiByChar}, {asciiByCode, asciiByCode}, {9, asciiByCode}} {
		if got := asciiModeClamp(tc.in); got != tc.want {
			t.Errorf("asciiModeClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// 两档各吃什么字、标题跟着换、点方格与敲字都写回宿主，而三句报错各指一处。
func TestAsciiTool(t *testing.T) {
	code, mode := 27, asciiByCode
	tt := ui.NewTester(func() {
		AsciiTool("ascii", &code, &mode, AsciiToolOptions{Hint: "Number takes 27, 0x1B or U+001B."})
	}, 560, 620)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "27")
	find(t, tt, "0x1B")
	find(t, tt, "0001 1011")
	find(t, tt, "^[")
	find(t, tt, "ESC")
	find(t, tt, "Number takes 27, 0x1B or U+001B.")
	// 方格上只有一个 caret，那一句「27 ESC」才是它的名字（图标规范 A 档）。
	find(t, tt, "27 ESC")
	click(t, tt, "Bin Copy")
	if got := tt.Clipboard(); got != "0001 1011" {
		t.Errorf("clipboard = %q, want the bit reading", got)
	}
	// 点一颗方格就把那个码位交给宿主：查控制字符的人手里正有一颗不认识的字节。
	click(t, tt, "7 BEL")
	if code != 7 {
		t.Errorf("host code = %d, want 7", code)
	}
	find(t, tt, "BEL")
	// 换档写回宿主，输入格的标题跟着换：对着一格写着 Code 的框敲 A 会让人怀疑自己。
	click(t, tt, "Character → number")
	if mode != asciiByChar {
		t.Errorf("host mode = %d, want it written back", mode)
	}
	find(t, tt, "Character")
	missing(t, tt, "Code")
	// caret 那一串是这一档自己写的，抄回去还得是同一颗。
	click(t, tt, "Character")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("^G")
	tt.Frame()
	missing(t, tt, "one character only")
	if code != 7 {
		t.Errorf("host code = %d after retyping the caret, want 7", code)
	}
	click(t, tt, "Character")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("AB")
	tt.Frame()
	find(t, tt, "one character only")
	missing(t, tt, "beyond ASCII (0–127)")
	click(t, tt, "Character")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("é")
	tt.Frame()
	find(t, tt, "beyond ASCII (0–127)")
	click(t, tt, "Character")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("A")
	tt.Frame()
	// 打对了一串，上一句报错要自己收掉；可打印那一段没有缩写，Name 那行只能答「printable」。
	find(t, tt, "printable")
	missing(t, tt, "beyond ASCII (0–127)")
	if code != 65 {
		t.Errorf("host code = %d, want 65", code)
	}
	find(t, tt, "0x41")
	// 换回数那一档，同一串 "A" 就成了「根本不是数」——两档的判据本来就不同。
	click(t, tt, "Number → character")
	find(t, tt, "Code")
	missing(t, tt, "Character")
	click(t, tt, "Code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("200")
	tt.Frame()
	find(t, tt, "beyond ASCII (0–127)")
	// 宿主在别处改了码位，五行读数与那一排亮格都跟上；读数不写回宿主。
	code = 13
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "0x0D")
	find(t, tt, "CR")
	if code != 13 {
		t.Errorf("host code = %d, want the readings not to write back", code)
	}
}

// 两档的标题、那颗钮的字与三句报错都归宿主；没给说明就不摆说明。
func TestAsciiToolWords(t *testing.T) {
	code, mode := 65, asciiByChar
	tt := ui.NewTester(func() {
		AsciiTool("asciiw", &code, &mode, AsciiToolOptions{
			CharInput: "Paste a character",
			Binary:    "Bits",
			Printable: "printable char",
			Many:      "only one",
		})
	}, 560, 620)
	tt.Advance(300 * time.Millisecond)
	// 宿主给的档位从第二档起：标题与输入框吃法都跟着这一档。
	find(t, tt, "Paste a character")
	missing(t, tt, "Character")
	click(t, tt, "Bits Copy")
	if got := tt.Clipboard(); got != "0100 0001" {
		t.Errorf("clipboard = %q, want the bit reading", got)
	}
	click(t, tt, "Paste a character")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("AB")
	tt.Frame()
	find(t, tt, "only one")
	// 可打印那一段的回答也归宿主。
	find(t, tt, "printable char")
}

// 没给标签、没给那两根绑定，就装不出一个能改的 ASCII 面板。
func TestAsciiToolNeeds(t *testing.T) {
	code, mode := 7, asciiByCode
	panics(t, "no label", func() {
		render(func() { AsciiTool("", &code, &mode, AsciiToolOptions{}) })
	})
	panics(t, "no code", func() {
		render(func() { AsciiTool("ascii", nil, &mode, AsciiToolOptions{}) })
	})
	panics(t, "no mode", func() {
		render(func() { AsciiTool("ascii", &code, nil, AsciiToolOptions{}) })
	})
}
