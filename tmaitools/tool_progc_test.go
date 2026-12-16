package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 位宽掩码、移位口径与字节序反转是这一件会算错的地方：错一位，屏上仍然像一个数。
func TestProgHelpers(t *testing.T) {
	for _, tc := range []struct {
		in    string
		width int
		want  uint64
	}{
		{"0", 8, 0},
		{"255", 8, 0xFF},
		{"0xFF", 8, 0xFF},
		{"0XfF", 8, 0xFF},
		{"0xFF FF", 16, 0xFFFF}, // 从 hexdump 里抄来的串带空格，粘进来该读得回
		{"0x1FF", 8, 0xFF},      // 装不进 8 位就收进 8 位：框里随即重写为 0xFF，收掉的那一位摆在明面上
		{"0b1010", 8, 10},
		{"0o777", 16, 511},
		{"-1", 8, 0xFF}, // 写寄存器时手上是 -5，屏上要看的是那串字节
		{"-5", 8, 0xFB},
		{"-5", 16, 0xFFFB},
		{"+7", 8, 7},
		{"18446744073709551615", 64, ^uint64(0)},
	} {
		got, err := parseProg(tc.in, tc.width)
		if err != nil {
			t.Errorf("parseProg(%q, %d) failed: %v", tc.in, tc.width, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseProg(%q, %d) = %#x, want %#x", tc.in, tc.width, got, tc.want)
		}
	}
	for _, bad := range []string{"", "   ", "0x", "0xzz", "1.5", "0xFF_FF", "12o", "abc"} {
		if _, err := parseProg(bad, 32); err == nil {
			t.Errorf("parseProg(%q) took a bad literal", bad)
		}
	}
	// 64 位那一档的掩码必须走单独一句：Go 里 ^uint64(0)<<64 定义为 0，
	// 拿它当掩码会把 64 位运算全抹成零，而那是这一件最常用的一档。
	for _, tc := range []struct {
		width int
		want  uint64
	}{{8, 0xFF}, {16, 0xFFFF}, {32, 0xFFFFFFFF}, {64, ^uint64(0)}, {7, 0xFFFFFFFF}} {
		if got := progMask(tc.width); got != tc.want {
			t.Errorf("progMask(%d) = %#x, want %#x", tc.width, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{
		{8, 8}, {16, 16}, {32, 32}, {64, 64}, {0, 32}, {-1, 32}, {7, 32}, {128, 32},
	} {
		if got := progWidthOf(tc.in); got != tc.want {
			t.Errorf("progWidthOf(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 有符号那一行是每天要判的事：0xFF 到底是 255 还是 -1，只给一边等于替人赌一边。
	for _, tc := range []struct {
		v     uint64
		width int
		want  int64
	}{
		{0xFF, 8, -1}, {0x7F, 8, 127}, {0x80, 8, -128}, {0, 8, 0},
		{0x8000, 16, -32768}, {0xFFFF, 32, 65535}, {0xFFFFFFFF, 32, -1},
		{^uint64(0), 64, -1}, {1 << 63, 64, -(1 << 63)},
	} {
		if got := progSigned(tc.v, tc.width); got != tc.want {
			t.Errorf("progSigned(%#x, %d) = %d, want %d", tc.v, tc.width, got, tc.want)
		}
	}
	for _, tc := range []struct {
		v     uint64
		width int
		want  string
	}{
		{5, 8, "0000 0101"}, {0xA5, 8, "1010 0101"}, {0, 32, "0000 0000 0000 0000 0000 0000 0000 0000"},
		{0x8000, 16, "1000 0000 0000 0000"}, {1, 32, "0000 0000 0000 0000 0000 0000 0000 0001"},
	} {
		if got := progBits(tc.v, tc.width); got != tc.want {
			t.Errorf("progBits(%#x, %d) = %q, want %q", tc.v, tc.width, got, tc.want)
		}
	}
	for _, tc := range []struct {
		v     uint64
		width int
		want  string
	}{
		{0, 8, "0x00"}, {255, 8, "0xFF"}, {0xF0, 16, "0x00F0"},
		{0x1234, 16, "0x1234"}, {0x12345, 32, "0x0001 2345"},
		{^uint64(0), 64, "0xFFFF FFFF FFFF FFFF"},
	} {
		got := progText(tc.v, tc.width)
		if got != tc.want {
			t.Errorf("progText(%#x, %d) = %q, want %q", tc.v, tc.width, got, tc.want)
		}
		// 写出去的那一串必须读得回来：输入框每一轮都会被它重写一次。
		back, err := parseProg(got, tc.width)
		if err != nil || back != progWrap(tc.v, tc.width) {
			t.Errorf("progText(%#x, %d) = %q does not read back (%v)", tc.v, tc.width, got, err)
		}
	}
	for _, tc := range []struct {
		v     uint64
		width int
		want  string
	}{
		{0, 8, "00"}, {0xF0, 8, "F0"}, {0xF, 16, "000F"}, {0x12345, 32, "00012345"},
		{^uint64(0), 64, "FFFFFFFFFFFFFFFF"}, {0x1FF, 8, "FF"},
	} {
		if got := progHex(tc.v, tc.width); got != tc.want {
			t.Errorf("progHex(%#x, %d) = %q, want %q", tc.v, tc.width, got, tc.want)
		}
	}
	// 移位是「掩码之后的逻辑移位」：寄存器里没有第 9 位，溢出的数留在屏上就是把工具的
	// 算术错怪到用户的代码上。移位数超过位宽一律得 0，而不是照 Go 那样按 64 取模。
	for _, tc := range []struct {
		v, arg uint64
		op     int
		width  int
		want   uint64
	}{
		{0xF0, 0x3C, progAnd, 8, 0x30},
		{0xF0, 0x0F, progOr, 8, 0xFF},
		{0xF0, 0xFF, progXor, 8, 0x0F},
		{0x0F, 0, progNot, 8, 0xF0},
		{0xFFFF, 0, progNot, 16, 0},
		{0x01, 7, progShl, 8, 0x80},
		{0x80, 1, progShl, 8, 0},
		{0x80, 8, progShl, 8, 0},
		{0x80, 72, progShl, 8, 0}, // Go 会把 72 当成 8，这一档要的是「全移出去」
		{0x80, 4, progShr, 8, 0x08},
		{0x80, 9, progShr, 8, 0},
		{0x01, 9, progShr, 16, 0},
		{0xAABBCCDD, 0, progBswap, 32, 0xDDCCBBAA},
		{0x1234, 0, progBswap, 16, 0x3412},
		{0xAB, 0, progBswap, 8, 0xAB}, // 8 位档只有一个字节，翻它等于什么都没做
		{0xF0, 0xFFFF, progAnd, 8, 0xF0},
		{0x1FF, 0xFF, progAnd, 8, 0xFF}, // 主数先被收进 8 位，再与掩码相与
	} {
		if got := progApply(tc.v, tc.arg, tc.op, tc.width); got != tc.want {
			t.Errorf("progApply(%#x, %#x, %d, %d) = %#x, want %#x",
				tc.v, tc.arg, tc.op, tc.width, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{
		{-1, progAnd}, {0, progAnd}, {progBswap, progBswap}, {progBswap + 1, progAnd}, {99, progAnd},
	} {
		if got := progClampOp(tc.in); got != tc.want {
			t.Errorf("progClampOp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		in   int
		want bool
	}{{progAnd, true}, {progOr, true}, {progXor, true}, {progShl, true}, {progShr, true},
		{progNot, false}, {progBswap, false}} {
		if got := progNeedsArg(tc.in); got != tc.want {
			t.Errorf("progNeedsArg(%d) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// 置位数数的是屏上那一串 1，所以它必须与 Bin 那行自己对得上。
	for _, tc := range []struct {
		v     uint64
		width int
		want  int
	}{
		{0, 8, 0}, {0xFF, 8, 8}, {0xF0, 8, 4}, {0x8000, 16, 1}, {^uint64(0), 64, 64},
	} {
		if got := strings.Count(strings.ReplaceAll(progBits(tc.v, tc.width), " ", ""), "1"); got != tc.want {
			t.Errorf("popcount of %#x at %d = %d, want %d", tc.v, tc.width, got, tc.want)
		}
	}
}

// 四行常规读数随位宽换形，结果行随运算进出——这三件事都挂在那几根信号上。
func TestProgTool(t *testing.T) {
	value, width, op := uint64(0xF0), 8, progAnd
	tt := ui.NewTester(func() {
		ProgTool("progc", &value, &width, &op, ProgToolOptions{Hint: "Shifts are masked on both ends."})
	}, 560, 600)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "F0")
	find(t, tt, "240")
	find(t, tt, "1111 0000")
	find(t, tt, "-16")
	find(t, tt, "4 bits set")
	find(t, tt, "Shifts are masked on both ends.")
	// 操作数还空着，结果那行不该摆一个 0 上去：那会被读成「AND 一个空掩码就是 0」。
	missing(t, tt, "Result")
	click(t, tt, "Hex Copy")
	if got := tt.Clipboard(); got != "F0" {
		t.Errorf("clipboard = %q, want the bare hex so it can go straight into a mask", got)
	}
	// 填上操作数：结果行出现。
	click(t, tt, "Operand")
	tt.Type("0x3C")
	tt.Frame()
	find(t, tt, "Result")
	find(t, tt, "30")
	missing(t, tt, "not a number (0x hex, 0b binary, 0o octal)")
	// 换成一元的那一档：第二格连标题一起收走，结果当场就有。
	click(t, tt, "NOT")
	if op != progNot {
		t.Errorf("op = %d, want it written back", op)
	}
	missing(t, tt, "Operand")
	find(t, tt, "0F")
	// 换到移位：那一格改叫「Shift by」，因为它吃的是一位数而不是一个掩码。
	click(t, tt, "<<")
	find(t, tt, "Shift by")
	missing(t, tt, "Operand")
	// 上一格留下的 "0x3C" 在这边是移 60 位——8 位档里移出去就是 0。
	find(t, tt, "Result")
	click(t, tt, "Shift by")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1")
	tt.Frame()
	find(t, tt, "E0")
	// 换位宽：四行读数得跟着换成新位宽的形，有符号那一行还要翻号。（框里那串字的
	// 重排是看不见的——输入内容不进 tester 的字表，所以这里量的是读数。）
	click(t, tt, "16")
	if width != 16 {
		t.Errorf("width = %d, want it written back", width)
	}
	find(t, tt, "0000 0000 1111 0000")
	find(t, tt, "240")
	// 十六进制那行跟着补到整宽：它与 Bin 行是同一个数的两种形，得能按 nibble 对上。
	find(t, tt, "00F0")
	missing(t, tt, "-16")
	// 64 位那一档的掩码单走一句：^uint64(0)<<64 在 Go 里是 0，抹成零的话读数会齐齐变 0。
	click(t, tt, "64")
	missing(t, tt, "0000 0000 1111 0000")
	find(t, tt, "00000000000000F0")
	click(t, tt, "Value")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0xFFFFFFFFFFFFFFFF")
	tt.Frame()
	find(t, tt, "18446744073709551615")
	find(t, tt, "FFFFFFFFFFFFFFFF")
	find(t, tt, "-1")
	// 置位数那句先前是装配那一轮的快照，读数行换了它不换——六十四位全 1 配「4 bits set」。
	find(t, tt, "64 bits set")
	missing(t, tt, "4 bits set")
	if value != ^uint64(0) {
		t.Errorf("host value = %#x, want the 64-bit all-ones", value)
	}
	// 打歪的串：四行整组收回去，只留那句红字——摆着 0 会被人读成「我刚才那个数就是 0」。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	tt.Frame()
	find(t, tt, "not a number (0x hex, 0b binary, 0o octal)")
	missing(t, tt, "Hex")
	missing(t, tt, "Copy")
	// 收回一位：红字自己走，读数自己回。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x1234")
	tt.Frame()
	missing(t, tt, "not a number (0x hex, 0b binary, 0o octal)")
	find(t, tt, "0000000000001234")
	find(t, tt, "4660")
}

// 宿主给的字可以换，说明句不给就不画。
func TestProgToolWords(t *testing.T) {
	value, width, op := uint64(0x12), 8, progNot
	tt := ui.NewTester(func() {
		ProgTool("progcw", &value, &width, &op, ProgToolOptions{
			Input: "Register", Width: "Bits", Hex: "As hex", Pop: "%d on", Copy: "Grab", Bad: "no",
		})
	}, 560, 600)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Register")
	find(t, tt, "Bits")
	find(t, tt, "As hex")
	find(t, tt, "2 on")
	// 框里那串 "0x12" 是查不到的——输入内容不进 tester 的字表，所以这里量的是
	// 读数行本身：位宽 8 的时候 Bin 只有八位。
	find(t, tt, "0001 0010")
	missing(t, tt, "Value")
	missing(t, tt, "Width")
	missing(t, tt, "4 bits set")
	// 一元的那一档不给第二格，结果行直接就在。
	find(t, tt, "Result")
	find(t, tt, "ED")
	click(t, tt, "As hex Grab")
	// 十六进制那行不带 0x 也不补零：算出来的多半是要抄进代码里的掩码，
	// 带前缀反而多删一次。取 0x12 而不是 1，是为了让这一串不与十进制那行撞成一个字。
	if got := tt.Clipboard(); got != "12" {
		t.Errorf("clipboard = %q, want the bare hex reading", got)
	}
}

// 没给宿主那三样，就装不出一个认得的工具。
func TestProgToolNeeds(t *testing.T) {
	value := uint64(0xAB)
	width, op := 8, progOr
	panics(t, "no label", func() {
		render(func() { ProgTool("", &value, &width, &op, ProgToolOptions{}) })
	})
	panics(t, "no value", func() {
		render(func() { ProgTool("progc", nil, &width, &op, ProgToolOptions{}) })
	})
	panics(t, "no width", func() {
		render(func() { ProgTool("progc", &value, nil, &op, ProgToolOptions{}) })
	})
	panics(t, "no op", func() {
		render(func() { ProgTool("progc", &value, &width, nil, ProgToolOptions{}) })
	})
	// 认不得的位宽与越界的运算都不该 panic：退到 32 位与 AND，屏上按那两档画。
	badw, bado := 7, 99
	tt := ui.NewTester(func() { ProgTool("progcz", &value, &badw, &bado, ProgToolOptions{}) }, 520, 520)
	tt.Advance(300 * time.Millisecond)
	if badw != 32 {
		t.Errorf("width = %d, want it clamped to 32", badw)
	}
	if bado != progAnd {
		t.Errorf("op = %d, want it clamped to AND", bado)
	}
	// 钳过之后按 32 位档画：0xAB 的读数是 171，十六进制与 Bin 行都补齐到整宽。
	find(t, tt, "000000AB")
	find(t, tt, "171")
	find(t, tt, "0000 0000 0000 0000 0000 0000 1010 1011")
	find(t, tt, "Operand")
}
