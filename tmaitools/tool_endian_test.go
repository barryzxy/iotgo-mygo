package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// rowsOf 数一段读数在屏上出现了几次：字节序那件该把重复的排列收掉，
// 而「少一行」是 find/missing 说不出来的一件事。
func rowsOf(tt *ui.Tester, s string) int {
	n := 0
	for _, got := range tt.Texts() {
		if got == s {
			n++
		}
	}
	return n
}

// 排列、位宽与字母名都是会算错的东西，先在纯函数上钉死。
func TestEndianHelpers(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{-5, 32}, {0, 32}, {1, 16}, {16, 16}, {17, 32}, {32, 32}, {33, 64}, {128, 64},
	} {
		if got := endianWidth(tc.in); got != tc.want {
			t.Errorf("endianWidth(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	if wordMask(16) != 0xFFFF || wordMask(0) != 0xFFFF_FFFF || wordMask(64) != ^uint64(0) {
		t.Errorf("wordMask disagrees with the widths: %#x %#x", wordMask(16), wordMask(32))
	}
	// 只看低字：16 位档里的 A 是那 16 位自己的最高位，不是整枚 uint64 的第一字节。
	if got := byteAt(0x12345678, 16, 0); got != 0x56 {
		t.Errorf("byteAt(…, 16, 0) = %02X, want 56", got)
	}
	for i, want := range []byte{0x12, 0x34, 0x56, 0x78} {
		if got := byteAt(0x12345678, 32, i); got != want {
			t.Errorf("byteAt(…, 32, %d) = %02X, want %02X", i, got, want)
		}
	}
	if byteAt(0x12345678, 32, 4) != 0 || byteAt(0x12345678, 32, -1) != 0 {
		t.Error("byteAt out of range returned a byte")
	}
	for _, tc := range []struct {
		n, order int
		want     string
	}{
		{4, orderSame, "ABCD"}, {4, orderReverse, "DCBA"},
		{4, orderPairSwap, "BADC"}, {4, orderHalfSwap, "CDAB"},
		{2, orderSame, "AB"}, {2, orderReverse, "BA"},
		{2, orderPairSwap, "BA"}, {2, orderHalfSwap, "BA"},
		{8, orderSame, "ABCDEFGH"}, {8, orderPairSwap, "BADCFEHG"}, {8, orderHalfSwap, "EFGHABCD"},
	} {
		if got := orderLetters(tc.n, tc.order); got != tc.want {
			t.Errorf("orderLetters(%d, %d) = %q, want %q", tc.n, tc.order, got, tc.want)
		}
	}
	// 两个字节时三种「换法」其实是同一串，摆四行就是三行重复的噪音。
	if got := orderRows(2); len(got) != 2 || orderLetters(2, got[0]) != "AB" || orderLetters(2, got[1]) != "BA" {
		t.Errorf("orderRows(2) = %v, want AB then BA", got)
	}
	if len(orderRows(4)) != 4 || len(orderRows(8)) != 4 {
		t.Error("orderRows collapsed the wide words")
	}
	for _, tc := range []struct {
		order int
		want  string
	}{
		{orderSame, "12 34 56 78"}, {orderReverse, "78 56 34 12"},
		{orderPairSwap, "34 12 78 56"}, {orderHalfSwap, "56 78 12 34"},
	} {
		if got := hexOrder(0x12345678, 4, tc.order); got != tc.want {
			t.Errorf("hexOrder(order %d) = %q, want %q", tc.order, got, tc.want)
		}
	}
	// 复制出去的串要能贴回输入框：分组空格是解析器认得的那种。
	if _, err := parseRadix(hexOrder(0x12345678, 4, orderSame), 16); err != nil {
		t.Errorf("the row text will not parse back: %v", err)
	}
}

// 字节排、四行读数与位宽开关说的是同一个数。
func TestEndianTool(t *testing.T) {
	value, width := uint64(0x12345678), 32
	tt := ui.NewTester(func() {
		EndianTool("endian", &value, &width, EndianToolOptions{Hint: "A is the high byte"})
	}, 520, 460)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "12 34 56 78")
	find(t, tt, "78 56 34 12")
	find(t, tt, "34 12 78 56")
	find(t, tt, "56 78 12 34")
	find(t, tt, "A is the high byte")
	// 抄屏上那一行，不是抄装配那一刻的旧值。
	click(t, tt, "BADC Copy")
	if got := tt.Clipboard(); got != "34 12 78 56" {
		t.Errorf("clipboard = %q, want the swapped row", got)
	}
	// 打完一串十六进制，低字落进宿主，框与读数都换成规范形态。
	click(t, tt, "Value")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("AB CD")
	tt.Frame()
	if value != 0xABCD {
		t.Errorf("value = %#x, want 0xABCD", value)
	}
	find(t, tt, "00 00 AB CD")
	missing(t, tt, "not a hex number")
	// 越界的字只报，不动值：截断会让宿主与读数各说一头。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("12 34 56 78 9a")
	tt.Frame()
	if value != 0xABCD {
		t.Errorf("value = %#x after an entry too wide, want it left alone", value)
	}
	find(t, tt, "too many bytes for this word")
	// 位宽收到 16：只摆那两个字节的读数，重复的排列不再占第二行。
	click(t, tt, "16")
	if width != 16 {
		t.Errorf("width = %d, want 16", width)
	}
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "AB CD")
	find(t, tt, "CD AB")
	missing(t, tt, "too many bytes for this word")
	if got := rowsOf(tt, "CD AB"); got != 1 {
		t.Errorf("the swapped text shows %d times, want the duplicates collapsed", got)
	}
	// 换到 64 位，字节排多出六格，读数按八个字节重写。
	click(t, tt, "64")
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "00 00 00 00 00 00 AB CD")
	// 宿主从别处改了值：格子的字与读数都得跟着走，这里没有别的事件替它重写。
	value = 0xFEEDFACE
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "00 00 00 00 FE ED FA CE")
	// 位宽 64 时装得下 0xFEEDFACE，回框里那一串仍是合法读数，不该留着上一轮的错。
	click(t, tt, "Value")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("FFFF FFFF FFFF FFFF")
	tt.Frame()
	if value != ^uint64(0) {
		t.Errorf("value = %#x, want the full 64-bit word", value)
	}
	missing(t, tt, "too many bytes for this word")
}

// 没给宿主那份数或位宽，就装不出一个认得的工具。
func TestEndianToolNeeds(t *testing.T) {
	v, w := uint64(1), 16
	panics(t, "no label", func() { render(func() { EndianTool("", &v, &w, EndianToolOptions{}) }) })
	panics(t, "no value", func() { render(func() { EndianTool("endian", nil, &w, EndianToolOptions{}) }) })
	panics(t, "no width", func() { render(func() { EndianTool("endian", &v, nil, EndianToolOptions{}) }) })
}
