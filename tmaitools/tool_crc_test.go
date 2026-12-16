package tmaitools

import (
	"hash/crc32"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// crcByName 按名字取那一档：测试认名字而不是它在表里的位置，调顺序也不影响这一例。
func crcByName(t *testing.T, name string) crcSpec {
	t.Helper()
	for _, sp := range crcSpecs() {
		if sp.name == name {
			return sp
		}
	}
	t.Fatalf("no CRC spec named %q", name)
	return crcSpec{}
}

// 反转、掩码与那几档参数是会算错的东西，先在纯函数上钉死。
func TestCRCHelpers(t *testing.T) {
	if crcMask(8) != 0xFF || crcMask(16) != 0xFFFF || crcMask(32) != ^uint32(0) {
		t.Errorf("crcMask disagrees with the widths: %#x %#x", crcMask(16), crcMask(32))
	}
	// 0x8005 倒过来是 0xA001，这正是反转档把多项式写进代码时的那个数。
	for _, tc := range []struct {
		v    uint32
		n    int
		want uint32
	}{
		{0x8005, 16, 0xA001}, {0x1021, 16, 0x8408}, {0x04C11DB7, 32, 0xEDB88320},
		{0x07, 8, 0xE0}, {0, 32, 0},
	} {
		if got := crcRev(tc.v, tc.n); got != tc.want {
			t.Errorf("crcRev(%#X, %d) = %#X, want %#X", tc.v, tc.n, got, tc.want)
		}
	}
	// 每档都得 reproduce 它自己写着的那个 check：参数抄反一位就整串不对。
	for _, sp := range crcSpecs() {
		if got := crcRun([]byte("123456789"), sp); got != sp.check {
			t.Errorf("%s = %#X, want the published %#X", sp.name, got, sp.check)
		}
	}
	// 以太网那一档与标准库对表：check 值只有一个数，几条长短不一的帧才试得出
	// 反转与初值是不是每轮都走对了。
	for _, in := range []string{"", "a", "abc", "The quick brown fox", string(make([]byte, 64))} {
		want := crc32.ChecksumIEEE([]byte(in))
		if got := crcRun([]byte(in), crcByName(t, "CRC-32")); got != want {
			t.Errorf("CRC-32(%q) = %#X, stdlib says %#X", in, got, want)
		}
	}
	// 六档的进出反转都是成对开的，那条「只倒一头」的分支在表里走不到，
	// 就直接拿合成档位试它。那三个数来自教科书式的另一套走法（把每个输入字节
	// 按位倒过来、全程 MSB first、末尾按 refOut 决定要不要整体倒）——同一套走法
	// 复现了标准库的 CRC-32 与上面那六个 check 值。
	for _, tc := range []struct {
		sp   crcSpec
		want uint32
	}{
		{crcSpec{width: 16, poly: 0x8005, init: 0xFFFF, refIn: true}, 0xECD2},
		{crcSpec{width: 16, poly: 0x1021, init: 0xFFFF, refOut: true}, 0x8D94},
		{crcSpec{width: 8, poly: 0x9B, init: 0xFF, refIn: true, xorOut: 0xAA}, 0x3E},
	} {
		if got := crcRun([]byte("123456789"), tc.sp); got != tc.want {
			t.Errorf("mixed-ref spec %#v = %#X, want %#X", tc.sp, got, tc.want)
		}
	}
	// 补零到位宽：抄回去要能对上帧里那两位。
	if crcHex(0x37, 16) != "0037" || crcHex(0xF4, 8) != "F4" || crcHex(0xCBF43926, 32) != "CBF43926" {
		t.Errorf("crcHex does not pad to the width: %q %q", crcHex(0x37, 16), crcHex(0xF4, 8))
	}
	if crcSwap(0x4B37, 16) != "37 4B" || crcSwap(0xCBF43926, 32) != "26 39 F4 CB" {
		t.Errorf("crcSwap = %q and %q, want low byte first", crcSwap(0x4B37, 16), crcSwap(0xCBF43926, 32))
	}
	if crcSwap(0xF4, 8) != "F4" {
		t.Error("an 8-bit swap grew a byte")
	}
	// 线上那行抄回来要能进 dump 件，两用的是同一种写法。
	if _, err := parseHexBytes(crcSwap(0xCBF43926, 32)); err != nil {
		t.Errorf("the wire text will not parse back: %v", err)
	}
	if crcChoice(-1, 6) != 0 || crcChoice(6, 6) != 0 || crcChoice(9, 6) != 0 || crcChoice(3, 6) != 3 {
		t.Error("crcChoice let an out-of-range index through")
	}
	seen := map[string]bool{}
	for _, sp := range crcSpecs() {
		if seen[sp.name] {
			t.Errorf("two algorithms are called %s", sp.name)
		}
		seen[sp.name] = true
		if sp.width%8 != 0 || sp.width < 8 || sp.width > 32 {
			t.Errorf("%s has width %d, which this loop cannot walk", sp.name, sp.width)
		}
	}
}

// 一屏三行读数说的是同一份字节：档位、输入与那句转换都得跟着走。
func TestCRCTool(t *testing.T) {
	hex, plain, choice := "31 32 33 34 35 36 37 38 39", "", 3
	tt := ui.NewTester(func() { CRCTool("crc", &hex, &plain, &choice, CRCToolOptions{}) }, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "MODBUS")
	find(t, tt, "4B37")
	// 三行各抄各的：屏上的字、十进制、线上低字节在前那一串。
	click(t, tt, "CRC Copy")
	if got := tt.Clipboard(); got != "4B37" {
		t.Errorf("clipboard = %q, want the padded hex", got)
	}
	click(t, tt, "Decimal Copy")
	if got := tt.Clipboard(); got != "19255" {
		t.Errorf("decimal = %q, want 19255", got)
	}
	click(t, tt, "On wire Copy")
	if got := tt.Clipboard(); got != "37 4B" {
		t.Errorf("wire = %q, want the low byte first", got)
	}
	missing(t, tt, "not a hex byte string")
	missing(t, tt, "Type bytes to checksum")
	// 点一档就是换参数：读数重写一遍，宿主记下的也换成那个下标。
	click(t, tt, "CRC-32")
	if choice != 5 {
		t.Errorf("choice = %d, want 5", choice)
	}
	find(t, tt, "CBF43926")
	missing(t, tt, "4B37")
	// 宿主从别处选了 CCITT：这一轮要把读数换成它的初值档。
	choice = 2
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "29B1")
	// 敲进去的原文只往十六进制那格单向写：反向解不成字。
	click(t, tt, "Text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abc")
	tt.Frame()
	if plain != "abc" {
		t.Errorf("host text = %q, want what was typed", plain)
	}
	choice = 5
	tt.Advance(50 * time.Millisecond)
	click(t, tt, "Use as hex")
	if hex != "61 62 63" {
		t.Errorf("host hex = %q, want 61 62 63", hex)
	}
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "352441C2")
	// 解不出一个字节就报那句空话，别把初值当结果留在屏上。
	click(t, tt, "Hex")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	tt.Frame()
	find(t, tt, "not a hex byte string")
	find(t, tt, "Type bytes to checksum")
	missing(t, tt, "On wire Copy")
	missing(t, tt, "352441C2")
	// 改回一串能解的字节，报错与那句空话都该收回去。这一档有初值与末异或，
	// 所以单个 00 字节的 CRC 不是全零——那正是「00000000 说明算错了」的一种误读。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("00")
	tt.Frame()
	missing(t, tt, "not a hex byte string")
	missing(t, tt, "Type bytes to checksum")
	find(t, tt, "D202EF8D")
}

// 宿主给的字可以换：说法写进去，默认那句就不该出现。
func TestCRCToolWords(t *testing.T) {
	hex, plain, choice := "31 32 33 34 35 36 37 38 39", "", 5
	tt := ui.NewTester(func() {
		CRCTool("crcw", &hex, &plain, &choice, CRCToolOptions{Hex: "Value", Empty: "Nothing yet"})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Value")
	missing(t, tt, "Type bytes to checksum")
	click(t, tt, "Value Copy")
	if got := tt.Clipboard(); got != "CBF43926" {
		t.Errorf("clipboard = %q, want the CRC-32 check value", got)
	}
}

// 没给宿主那三样，就装不出一个认得的工具。
func TestCRCToolNeeds(t *testing.T) {
	hex, plain := "31 32 33 34 35 36 37 38 39", ""
	choice := 0
	panics(t, "no label", func() {
		render(func() { CRCTool("", &hex, &plain, &choice, CRCToolOptions{}) })
	})
	panics(t, "no hex", func() {
		render(func() { CRCTool("crc", nil, &plain, &choice, CRCToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { CRCTool("crc", &hex, nil, &choice, CRCToolOptions{}) })
	})
	panics(t, "no choice", func() {
		render(func() { CRCTool("crc", &hex, &plain, nil, CRCToolOptions{}) })
	})
	// 越界的档位不该 panic，也不该把上一档的字留在屏上。
	bad := 99
	tt := ui.NewTester(func() { CRCTool("crbz", &hex, &plain, &bad, CRCToolOptions{}) }, 520, 460)
	tt.Advance(300 * time.Millisecond)
	if bad != 0 {
		t.Errorf("choice = %d, want it clamped to 0", bad)
	}
	find(t, tt, "CRC-8")
	find(t, tt, "F4")
}
