package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 半字节的顺序与「大于 9 就报」是会写歪的东西：读反一位，屏上的数看着仍然合理。
func TestBCDHelpers(t *testing.T) {
	for _, tc := range []struct {
		in   []byte
		want string
	}{
		{nil, ""},
		{[]byte{0x00}, "00"},
		{[]byte{0x23}, "23"},
		{[]byte{0x12, 0x34}, "1234"},
		{[]byte{0x99, 0x01}, "9901"},
	} {
		got, err := bcdDigits(tc.in)
		if err != nil {
			t.Errorf("bcdDigits(% X) failed: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("bcdDigits(% X) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// 任一字节里有一个半字节大于 9 就不是压缩 BCD：0x9A 硬读成 "910" 最难查，
	// 它长得像一个数。报错要点名是第几个字节，一帧里人只想知道改哪一位。
	for _, tc := range []struct {
		in []byte
		at string
	}{
		{[]byte{0x9A}, "byte 0 is 9A"},
		{[]byte{0x01, 0xF0}, "byte 1 is F0"},
		{[]byte{0x12, 0x3A}, "byte 1 is 3A"},
	} {
		_, err := bcdDigits(tc.in)
		if err == nil {
			t.Errorf("bcdDigits(% X) took a bad nibble", tc.in)
			continue
		}
		if !strings.Contains(err.Error(), "not packed BCD") {
			t.Errorf("bcdDigits(% X) error = %q, want it to say it is not packed BCD", tc.in, err)
		}
		if !strings.Contains(err.Error(), tc.at) {
			t.Errorf("bcdDigits(% X) error = %q, want it to name %q", tc.in, err, tc.at)
		}
	}
	// 奇数位在最左补零：人手写的 "9" 说的是 0x09，往右补就成了 0x90，一位数挪一个量级。
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"9", "09"},
		{"0", "00"},
		{"23", "23"},
		{"1 2 3 4", "12 34"}, // 把自己刚读到的那一行贴回来不该报错
		{"12345", "01 23 45"},
	} {
		bs, err := bcdBytes(tc.in)
		if err != nil {
			t.Errorf("bcdBytes(%q) failed: %v", tc.in, err)
		}
		if got := hexAll(bs); got != tc.want {
			t.Errorf("bcdBytes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"1a", "12-34", "12.34", "０１"} {
		if _, err := bcdBytes(bad); err == nil {
			t.Errorf("bcdBytes(%q) took a non-digit", bad)
		}
	}
	// 编完再读要回到补过零的那一串：这一往返回来的不是原话而是补位后的话，正是本件摊开给人看的东西。
	for _, s := range []string{"0", "9", "23", "9901", "1234567890"} {
		bs, err := bcdBytes(s)
		if err != nil {
			t.Errorf("round trip of %q broke: %v", s, err)
			continue
		}
		got, err := bcdDigits(bs)
		if err != nil {
			t.Errorf("round trip of %q unreadable: %v", s, err)
		}
		want := s
		if len(want)%2 != 0 {
			want = "0" + want
		}
		if got != want {
			t.Errorf("round trip of %q = %q, want %q", s, got, want)
		}
	}
	for _, tc := range []struct{ in, want int }{
		{-1, bcdDecode}, {0, bcdDecode}, {1, bcdEncode}, {2, bcdDecode}, {99, bcdDecode},
	} {
		if got := bcdModeClamp(tc.in); got != tc.want {
			t.Errorf("bcdModeClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 两行读数由同一个函数出：算不出就整份空着，半截的 hex 不该摆在一句报错旁边。
	for _, tc := range []struct {
		in            string
		mode          int
		digits, bytes string
	}{
		{"12 34", bcdDecode, "1234", "12 34"},
		{"0x23", bcdDecode, "23", "23"},
		{"9A", bcdDecode, "", ""},
		{"zz", bcdDecode, "", ""},
		{"", bcdDecode, "", ""},
		{"9", bcdEncode, "09", "09"},
		{"12345", bcdEncode, "012345", "01 23 45"},
		{"1a", bcdEncode, "", ""},
		{"", bcdEncode, "", ""},
	} {
		gotDigits, gotBytes := bcdPair(tc.in, tc.mode)
		if gotDigits != tc.digits || gotBytes != tc.bytes {
			t.Errorf("bcdPair(%q, %d) = %q/%q, want %q/%q",
				tc.in, tc.mode, gotDigits, gotBytes, tc.digits, tc.bytes)
		}
	}
	o := BCDToolOptions{Bad: "B", Illegal: "I", NotDigits: "N"}
	for _, tc := range []struct {
		in   string
		mode int
		want string
	}{
		{"", bcdDecode, ""}, // 还没打字不是错
		{"12 34", bcdDecode, ""},
		{"123", bcdDecode, "B"}, // 落单的半字节
		{"9A", bcdDecode, "I"},  // 抠得出字节，但里面有大于 9 的半字节
		{"", bcdEncode, ""},
		{"12345", bcdEncode, ""},
		{"1a", bcdEncode, "N"},
	} {
		if got := bcdComplain(tc.in, tc.mode, o); got != tc.want {
			t.Errorf("bcdComplain(%q, %d) = %q, want %q", tc.in, tc.mode, got, tc.want)
		}
	}
}

// 两行读数在两个方向上都摆着：编完再解回来看看是这一件的日常。
func TestBCDTool(t *testing.T) {
	text, mode := "12 34", bcdDecode
	tt := ui.NewTester(func() {
		BCDTool("bcd", &text, &mode, BCDToolOptions{Hint: "High nibble first."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "1234")
	find(t, tt, "High nibble first.")
	click(t, tt, "Digits Copy")
	if got := tt.Clipboard(); got != "1234" {
		t.Errorf("clipboard = %q, want the digits", got)
	}
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "12 34" {
		t.Errorf("clipboard = %q, want the bytes", got)
	}
	// 换方向：输入格那一份字换了意义，标题就得跟着换，不然人对着 Hex 敲数字。
	click(t, tt, "decimal → BCD")
	if mode != bcdEncode {
		t.Errorf("mode = %d, want it written back", mode)
	}
	find(t, tt, "Decimal")
	missing(t, tt, "Hex")
	click(t, tt, "Decimal")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9")
	tt.Frame()
	find(t, tt, "09")
	if text != "9" {
		t.Errorf("host text = %q, want the reading not to write back", text)
	}
	// 换回解码方向：输入格随标题一起重装，焦点没了，所以这里要重新点上再敲——
	// 不点的话那串 "9A" 根本不进框，报错那句自然也轮不到出现。
	click(t, tt, "BCD → decimal")
	find(t, tt, "Hex")
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9A")
	tt.Frame()
	find(t, tt, "a BCD digit is above 9")
	missing(t, tt, "Digits Copy")
	// 换回编码方向：同一串 "9A" 在那一边是「不是十进制数字」，不是「抠不出字节」。
	click(t, tt, "decimal → BCD")
	find(t, tt, "only decimal digits here")
	missing(t, tt, "a BCD digit is above 9")
}

// 宿主给的字可以换，说明句不给就不画。
func TestBCDToolWords(t *testing.T) {
	text, mode := "23", bcdDecode
	tt := ui.NewTester(func() {
		BCDTool("bcdw", &text, &mode, BCDToolOptions{Numbers: "Digits in", Digits: "Plain"})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Plain")
	find(t, tt, "Hex")
	missing(t, tt, "Digits in")
	missing(t, tt, "Digits Copy")
	click(t, tt, "decimal → BCD")
	find(t, tt, "Digits in")
	missing(t, tt, "Decimal")
	click(t, tt, "Plain Copy")
	if got := tt.Clipboard(); got != "23" {
		t.Errorf("clipboard = %q, want the padded digits", got)
	}
}

// 没给宿主那两样，就装不出一个认得的工具。
func TestBCDToolNeeds(t *testing.T) {
	text := "23"
	mode := bcdDecode
	panics(t, "no label", func() {
		render(func() { BCDTool("", &text, &mode, BCDToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { BCDTool("bcd", nil, &mode, BCDToolOptions{}) })
	})
	panics(t, "no mode", func() {
		render(func() { BCDTool("bcd", &text, nil, BCDToolOptions{}) })
	})
	// 越界的方向不该 panic，也不该把编码那一边的标题留在屏上。
	bad := 99
	tt := ui.NewTester(func() { BCDTool("bcdz", &text, &bad, BCDToolOptions{}) }, 520, 460)
	tt.Advance(300 * time.Millisecond)
	if bad != bcdDecode {
		t.Errorf("mode = %d, want it clamped to decode", bad)
	}
	find(t, tt, "Hex")
	find(t, tt, "23")
}
