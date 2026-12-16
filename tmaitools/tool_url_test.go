package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 保留字那两档集合是会写歪的东西：少留一个字符就与浏览器算出来的串对不上。
func TestURLHelpers(t *testing.T) {
	// 字母数字与 - _ . ~ ! * ' ( ) 两档都原样留着，这是 encodeURIComponent 的口径。
	for _, b := range []byte("AZaz09-_.~!*'()") {
		if !pctKeep(b, false) || !pctKeep(b, true) {
			t.Errorf("%q should survive both modes", b)
		}
	}
	// URL 的骨架字符只在整串档留着：把 / 编成 %2F 等于把地址拆了。
	for _, b := range []byte(";/:@&=+$,#") {
		if pctKeep(b, false) {
			t.Errorf("%q kept as a query value", b)
		}
		if !pctKeep(b, true) {
			t.Errorf("%q escaped inside a whole URL", b)
		}
	}
	for _, b := range []byte(" \"%<>\\^`{}|[]\x00") {
		if pctKeep(b, false) || pctKeep(b, true) {
			t.Errorf("%q kept, want it escaped", b)
		}
	}
	// 非 ASCII 一律不进集合，交给 UTF-8 的三颗 %XX。
	for _, b := range []byte("é") {
		if pctKeep(b, true) {
			t.Errorf("%#X kept, want the escaped bytes", b)
		}
	}
	// 每一行第二列是 encodeURIComponent、第三列是 encodeURI 在同一串字上答的结果。
	for _, tc := range []struct{ in, comp, whole string }{
		{"", "", ""},
		{"a b/c?d=é", "a%20b%2Fc%3Fd%3D%C3%A9", "a%20b/c?d=%C3%A9"},
		{"!*'()_-.,", "!*'()_-.%2C", "!*'()_-.,"},
		{";/:@&=+$,#", "%3B%2F%3A%40%26%3D%2B%24%2C%23", ";/:@&=+$,#"},
		{"%20+", "%2520%2B", "%2520+"},
		{"q=%7B%7D&x=1", "q%3D%257B%257D%26x%3D1", "q=%257B%257D&x=1"},
		{"你好", "%E4%BD%A0%E5%A5%BD", "%E4%BD%A0%E5%A5%BD"},
	} {
		if got := pctEncode(tc.in, false); got != tc.comp {
			t.Errorf("pctEncode(%q, false) = %q, want %q", tc.in, got, tc.comp)
		}
		if got := pctEncode(tc.in, true); got != tc.whole {
			t.Errorf("pctEncode(%q, true) = %q, want %q", tc.in, got, tc.whole)
		}
	}
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"plain", "plain"},
		{"a%20b", "a b"},
		{"%C3%A9", "é"},
		{"Hi%2F%E4%BD%A0", "Hi/你"},
		{"%2f", "/"},   // 小写的十六进制照样认
		{"a+b", "a+b"}, // + 是不是空格取决于这段字从哪来，这里原样留着
		{"%25", "%"},
	} {
		got, err := pctDecode(tc.in)
		if err != nil {
			t.Errorf("pctDecode(%q) failed: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("pctDecode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// 解不开时报错，且已解出的前半照样交回——与 parseHexBytes 同一条口径。
	// 「%C3」那一例是截断：字节凑齐了，但它们不是一段 UTF-8；「%ED%A0%80」也凑齐了，
	// 只是解出来是个代理位，同样不该原样交回。
	for _, tc := range []struct{ in, head string }{
		{"%", ""}, {"%2", ""}, {"%zz", ""}, {"abc%zz", "abc"}, {"%C3", "\xC3"},
		{"%ED%A0%80", "\xED\xA0\x80"},
	} {
		if _, err := pctDecode(tc.in); err == nil {
			t.Errorf("pctDecode(%q) took the bad escape", tc.in)
		}
		if got, _ := pctDecode(tc.in); got != tc.head {
			t.Errorf("pctDecode(%q) = %q on error, want the %q unescaped so far", tc.in, got, tc.head)
		}
	}
	// 编完再解要回到原话：两档都试，因为整串档少编一批字符。
	for _, s := range []string{"", "a b/c?d=é", "你好 world", "?&=+%#", "\x00\x1f"} {
		for _, whole := range []bool{false, true} {
			got, err := pctDecode(pctEncode(s, whole))
			if err != nil {
				t.Errorf("round trip of %q broke: %v", s, err)
			}
			if got != s {
				t.Errorf("round trip of %q (whole=%v) = %q", s, whole, got)
			}
		}
	}
	for _, tc := range []struct{ in, want int }{{-1, urlEncode}, {0, urlEncode}, {1, urlDecode}, {2, urlEncode}, {99, urlEncode}} {
		if got := urlModeClamp(tc.in); got != tc.want {
			t.Errorf("urlModeClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// 编的时候两档并排，解的时候只剩一行——方向那两颗钮换的就是这块。
func TestURLTool(t *testing.T) {
	text, mode := "Hi/你", 0
	tt := ui.NewTester(func() {
		URLTool("url", &text, &mode, URLToolOptions{Hint: "A space becomes %20."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "Hi%2F%E4%BD%A0")
	find(t, tt, "Hi/%E4%BD%A0")
	find(t, tt, "A space becomes %20.")
	missing(t, tt, "Decoded")
	// 两行各抄各的：值那一行把 / 也编掉，整串那一行留着它。
	click(t, tt, "Query value Copy")
	if got := tt.Clipboard(); got != "Hi%2F%E4%BD%A0" {
		t.Errorf("clipboard = %q, want the escaped value", got)
	}
	click(t, tt, "Whole URL Copy")
	if got := tt.Clipboard(); got != "Hi/%E4%BD%A0" {
		t.Errorf("clipboard = %q, want the slash kept", got)
	}
	// 换方向：读数的标签与行数一起换，宿主编下的也换成那个下标。
	click(t, tt, "Decode")
	if mode != urlDecode {
		t.Errorf("mode = %d, want it written back", mode)
	}
	find(t, tt, "Hi/你")
	missing(t, tt, "Query value Copy")
	missing(t, tt, "Whole URL Copy")
	// 宿主从别处切回编码：这一轮要把两行读数重装回来。
	mode = urlEncode
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "Query value Copy")
	missing(t, tt, "Decoded Copy")
	// 敲一串解不开的进去：报错那句要出现，但已解出的前半得留在屏上。
	mode = urlDecode
	tt.Advance(50 * time.Millisecond)
	click(t, tt, "Text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("hello%zz")
	tt.Frame()
	find(t, tt, "a % must be followed by two hex digits")
	find(t, tt, "hello")
	// 改敲一段合法的转义，那句报错该收回去。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("hello%20world")
	tt.Frame()
	missing(t, tt, "a % must be followed by two hex digits")
	find(t, tt, "hello world")
	if text != "hello%20world" {
		t.Errorf("host text = %q, want the reading not to write back", text)
	}
}

// 宿主给的字可以换，说明句不给就不画。
func TestURLToolWords(t *testing.T) {
	text, mode := "%E4%BD%A0%E5%A5%BD", urlDecode
	tt := ui.NewTester(func() {
		URLTool("urlw", &text, &mode, URLToolOptions{Input: "Value", Decoded: "Plain", Hint: "Keep it plain."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Value")
	find(t, tt, "Plain")
	find(t, tt, "你好")
	find(t, tt, "Keep it plain.")
	missing(t, tt, "Text")
	click(t, tt, "Plain Copy")
	if got := tt.Clipboard(); got != "你好" {
		t.Errorf("clipboard = %q, want the decoded text", got)
	}
}

// 没给宿主那两样，就装不出一个认得的工具。
func TestURLToolNeeds(t *testing.T) {
	text := "a b"
	mode := urlEncode
	panics(t, "no label", func() {
		render(func() { URLTool("", &text, &mode, URLToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { URLTool("url", nil, &mode, URLToolOptions{}) })
	})
	panics(t, "no mode", func() {
		render(func() { URLTool("url", &text, nil, URLToolOptions{}) })
	})
	// 越界的方向不该 panic，也不该把解档那一行留在屏上。
	bad := 99
	tt := ui.NewTester(func() { URLTool("urlz", &text, &bad, URLToolOptions{}) }, 520, 460)
	tt.Advance(300 * time.Millisecond)
	if bad != urlEncode {
		t.Errorf("mode = %d, want it clamped to encode", bad)
	}
	find(t, tt, "a%20b")
	missing(t, tt, "Decoded Copy")
}
