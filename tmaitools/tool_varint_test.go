package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 续位、第十字节的上限与小端顺序是这一件唯一会算错的地方：错一位，读出来的数仍然像个数。
func TestVarintHelpers(t *testing.T) {
	// 每字节低七位是数、最高位是「后面还有」，最低七位在首字节。
	for _, tc := range []struct {
		in   []byte
		val  uint64
		used int
	}{
		{[]byte{0x00}, 0, 1},
		{[]byte{0x01}, 1, 1},
		{[]byte{0x7F}, 127, 1},
		{[]byte{0x80, 0x01}, 128, 2},
		{[]byte{0xAC, 0x02}, 300, 2},
		// 九字节续位加末字节的 1：这是 64 位装得下的最大那一格编码，长度刚好十字节。
		{[]byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}, 1 << 63, 10},
		// 后面还有别的数：used 只报这一个数吃掉的那几字节，剩下的留给调用方。
		{[]byte{0xAC, 0x02, 0x01}, 300, 2},
	} {
		val, used, code := varintRead(tc.in)
		if code != varintOK || val != tc.val || used != tc.used {
			t.Errorf("varintRead(% X) = %d/%d/%d, want %d/%d/OK", tc.in, val, used, code, tc.val, tc.used)
		}
	}
	// 末字节还指着「后面还有」是截断：帧没读完，回一个半成品数比报截断更坏。
	for _, in := range [][]byte{nil, {0x80}, {0xAC, 0x80}} {
		if _, _, code := varintRead(in); code != varintTruncated {
			t.Errorf("varintRead(% X) code = %d, want truncated", in, code)
		}
	}
	// 第十字节的位移到 63，只许再贡献一位；多出来的和第十一个字节一样都是装不下的数。
	// 这里报溢出而不是绕回：绕回来的值像一个合法 varint，只有拿它去对原报文的人才发现差了 2^64。
	for _, in := range [][]byte{
		{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02},
		{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01},
	} {
		if _, _, code := varintRead(in); code != varintOverflow {
			t.Errorf("varintRead(% X) code = %d, want overflow", in, code)
		}
	}
	for _, tc := range []struct {
		in   uint64
		want string
	}{
		{0, "00"}, // 最容易算错的就是它：空的那一位也要占一字节
		{1, "01"},
		{127, "7F"},
		{128, "80 01"},
		{300, "AC 02"},
		{16383, "FF 7F"},
		{16384, "80 80 01"},
	} {
		if got := hexAll(varintWrite(tc.in)); got != tc.want {
			t.Errorf("varintWrite(%d) = %s, want %s", tc.in, got, tc.want)
		}
	}
	// 编完再读要回到同一个数，且正好吃完：used 不等于长度就说明顺序写歪了。
	for _, v := range []uint64{0, 1, 127, 128, 300, 16384, 1 << 32, 1 << 63, ^uint64(0)} {
		bs := varintWrite(v)
		got, used, code := varintRead(bs)
		if code != varintOK || got != v || used != len(bs) {
			t.Errorf("round trip of %d = %d/%d/%d over %s", v, got, used, code, hexAll(bs))
		}
	}
	for _, tc := range []struct{ in, want int }{
		{-1, varintDecode}, {0, varintDecode}, {1, varintEncode}, {2, varintDecode}, {99, varintDecode},
	} {
		if got := varintModeClamp(tc.in); got != tc.want {
			t.Errorf("varintModeClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 三行读数由同一个函数出：used 为 0 就是「这一次什么都没算出来」，面板拿它当闸门。
	for _, tc := range []struct {
		in           string
		mode         int
		value, bytes string
		used, left   int
	}{
		{"AC 02", varintDecode, "300", "AC 02", 2, 0},
		{"AC 02 01", varintDecode, "300", "AC 02", 2, 1}, //  Bytes 只写被读走的前缀：下一字节才是下一个数
		{"0x2C", varintDecode, "44", "2C", 1, 0},         // 带 0x 前缀的一串也认：那是从别处抄来的形状
		{"80", varintDecode, "", "", 0, 0},
		{"zz", varintDecode, "", "", 0, 0},
		{"", varintDecode, "", "", 0, 0},
		{"300", varintEncode, "300", "AC 02", 2, 0},
		{"0", varintEncode, "0", "00", 1, 0},
		{"18446744073709551615", varintEncode, "18446744073709551615",
			"FF FF FF FF FF FF FF FF FF 01", 10, 0},
		{"18446744073709551616", varintEncode, "", "", 0, 0},
		{"ac", varintEncode, "", "", 0, 0},
		{"", varintEncode, "", "", 0, 0},
	} {
		st := varintStatOf(tc.in, tc.mode)
		if st.value != tc.value || st.bytes != tc.bytes || st.used != tc.used || st.left != tc.left {
			t.Errorf("varintStatOf(%q, %d) = %q/%q/%d/%d, want %q/%q/%d/%d",
				tc.in, tc.mode, st.value, st.bytes, st.used, st.left, tc.value, tc.bytes, tc.used, tc.left)
		}
	}
	o := VarintToolOptions{Bad: "B", NotNumber: "N", Truncated: "T", Overflow: "O"}
	for _, tc := range []struct {
		in   string
		mode int
		want string
	}{
		{"", varintDecode, ""}, // 还没打字不是错
		{"AC 02", varintDecode, ""},
		{"zz", varintDecode, "B"},
		{"80", varintDecode, "T"}, // 抠得出字节，但末字节还指着后面
		{"", varintEncode, ""},
		{"300", varintEncode, ""},
		{"ac", varintEncode, "N"}, // 编码那一格吃十进制，字母就不是数
		{"18446744073709551616", varintEncode, "O"},
	} {
		if got := varintComplain(tc.in, tc.mode, o); got != tc.want {
			t.Errorf("varintComplain(%q, %d) = %q, want %q", tc.in, tc.mode, got, tc.want)
		}
	}
	// 截断与溢出各占一句：改法不同，一个是「帧还没读完」，一个是「这数太大」。
	if varintComplain("80", varintDecode, o) == varintComplain("ac", varintEncode, o) {
		t.Error("truncated and not-a-number share one word")
	}
}

// 两行读数与计数行整组进出：换方向、改字节都得跟着重算。
func TestVarintTool(t *testing.T) {
	text, mode := "AC 02 01", varintDecode
	tt := ui.NewTester(func() {
		VarintTool("varint", &text, &mode, VarintToolOptions{Hint: "Low seven bits first."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "300")
	find(t, tt, "AC 02")
	find(t, tt, "2 bytes")
	// 计数说的是「还剩一字节没读走」，那正是这一件被打开的原因：报文里连着好几个数。
	find(t, tt, "1 left over")
	find(t, tt, "Low seven bits first.")
	click(t, tt, "Value Copy")
	if got := tt.Clipboard(); got != "300" {
		t.Errorf("clipboard = %q, want the number", got)
	}
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "AC 02" {
		t.Errorf("clipboard = %q, want only the bytes this number used", got)
	}
	// 换成没读完的一串：三行一起收回去，报错那句顶上——留着空值加一颗 Copy 只会让人以为算出来了。
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("80")
	tt.Frame()
	find(t, tt, `the last byte still says "more coming"`)
	missing(t, tt, "Value Copy")
	missing(t, tt, "2 bytes")
	// 换成一串读得通的：报错该自己收回去，而不是等人去点它。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("FF 7F")
	tt.Frame()
	missing(t, tt, `the last byte still says "more coming"`)
	find(t, tt, "16383")
	// 计数那两句必须现算：先前取的是装配那一轮的快照，串从两字节缩成一字节，
	// 上面两行换了数字，「几字节」那行还数着 2，「还剩一字节」那句也一直挂着。
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("7F")
	tt.Frame()
	find(t, tt, "127")
	find(t, tt, "1 bytes")
	missing(t, tt, "2 bytes")
	missing(t, tt, "1 left over")
	// 换方向：宿主要收到新的下标，输入格连标题一起重装。
	click(t, tt, "number → varint")
	if mode != varintEncode {
		t.Errorf("mode = %d, want it written back", mode)
	}
	find(t, tt, "Decimal")
	missing(t, tt, "Hex")
	// 同一串 "FF 7F" 在编码那一边是「不是十进制数」。换档当场就要重算：报错句滞后一档
	// 是最难查的那种歪——屏上明明已经换了新标题，红字还在说上一档的事。
	find(t, tt, "not a whole number")
	missing(t, tt, "Value Copy")
	// 输入格随标题重装，焦点没了，所以敲字之前要点上一下。
	click(t, tt, "Decimal")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("300")
	tt.Frame()
	find(t, tt, "AC 02")
	find(t, tt, "2 bytes")
	missing(t, tt, "not a whole number")
	missing(t, tt, "left over")
	if text != "300" {
		t.Errorf("host text = %q, want what was typed to reach the host, not the reading", text)
	}
	// 换回解码：同一串 "300" 在这边落单的半字节，报错得跟着换一句。
	click(t, tt, "varint → number")
	find(t, tt, "Hex")
	find(t, tt, "not a hex byte string")
	missing(t, tt, "not a whole number")
}

// 宿主给的字可以换，说明句不给就不画。
func TestVarintToolWords(t *testing.T) {
	text, mode := "300", varintEncode
	tt := ui.NewTester(func() {
		VarintTool("varintw", &text, &mode, VarintToolOptions{
			Numbers: "Number", Value: "As number", Bytes: "As bytes", Used: "%d long", Copy: "Grab",
		})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Number")
	find(t, tt, "As number")
	find(t, tt, "As bytes")
	find(t, tt, "2 long")
	find(t, tt, "AC 02")
	missing(t, tt, "Decimal")
	missing(t, tt, "Value")
	missing(t, tt, "2 bytes")
	click(t, tt, "As bytes Grab")
	if got := tt.Clipboard(); got != "AC 02" {
		t.Errorf("clipboard = %q, want the encoded bytes", got)
	}
}

// 没给宿主那两样，就装不出一个认得的工具。
func TestVarintToolNeeds(t *testing.T) {
	text := "AC 02"
	mode := varintDecode
	panics(t, "no label", func() {
		render(func() { VarintTool("", &text, &mode, VarintToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { VarintTool("varint", nil, &mode, VarintToolOptions{}) })
	})
	panics(t, "no mode", func() {
		render(func() { VarintTool("varint", &text, nil, VarintToolOptions{}) })
	})
	// 越界的方向不该 panic，也不该把编码那一边的标题留在屏上。
	bad := 99
	tt := ui.NewTester(func() { VarintTool("varintz", &text, &bad, VarintToolOptions{}) }, 520, 460)
	tt.Advance(300 * time.Millisecond)
	if bad != varintDecode {
		t.Errorf("mode = %d, want it clamped to decode", bad)
	}
	find(t, tt, "Hex")
	find(t, tt, "300")
	find(t, tt, "AC 02")
	missing(t, tt, "Decimal")
}
