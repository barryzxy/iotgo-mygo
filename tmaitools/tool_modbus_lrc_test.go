package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// LRC 是「相加取补」而不是「取反」：差一个 1 的每一帧都会被从站丢掉，
// 而那正是现场最难查的一种「程序没错、链路不通」。
func TestModbusLrcMath(t *testing.T) {
	for _, tc := range []struct {
		in   []byte
		want byte
	}{
		{nil, 0x00},
		{[]byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x02}, 0xFA},
		{[]byte{0x01, 0x06, 0x00, 0x01, 0x00, 0x03}, 0xF5},
		{[]byte{0xFF}, 0x01},
		{[]byte{0x00}, 0x00},
		// 溢出要丢掉：整帧相加只在字节里走，进位留着就多一位。
		{[]byte{0x80, 0x80}, 0x00},
	} {
		if got := mbLrc(tc.in); got != tc.want {
			t.Errorf("mbLrc(% X) = %02X, want %02X", tc.in, got, tc.want)
		}
		// 一条不变式：把算出的那一个字节接到后面，整段相加应该正好归零。
		var sum byte
		for _, b := range append(append([]byte(nil), tc.in...), mbLrc(tc.in)) {
			sum += b
		}
		if sum != 0 {
			t.Errorf("payload % X with its LRC sums to %02X, want 00", tc.in, sum)
		}
	}
	// 连写与分开写是两件事：帧里那一串不带空格，hexAll 带——用错了地方就发不出去。
	if got := mbHexRun([]byte{0x01, 0x0A, 0xFF}); got != "010AFF" {
		t.Errorf("mbHexRun = %q, want the frame form", got)
	}
	if got := hexAll([]byte{0x01, 0x0A}); got != "01 0A" {
		t.Errorf("hexAll = %q, want the human form", got)
	}
	// 校验那一头：短的、错的、对的，三样都要各就各位。
	if _, _, ok := mbCheck([]byte{0x01}); ok {
		t.Errorf("a one byte frame was checkable, want it not")
	}
	// 好的一帧就是面板上那行：01 03 00 00 00 02 的 LRC 是 FA。
	if got, want, ok := mbCheck([]byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x02, 0xFA}); !ok || got != 0xFA || want != 0xFA {
		t.Errorf("good frame = %02X/%02X ok=%v, want FA/FA/true", got, want, ok)
	}
	if got, want, ok := mbCheck([]byte{0x01, 0x03, 0xFB}); !ok || got == want {
		t.Errorf("bad frame = %02X/%02X ok=%v, want the two bytes apart", got, want, ok)
	}
}

// 面板要钉的是两格各算各的：载荷那格出整行，粘进来的那一行出比对，
// 而错帧报的是「算出来是几、帧里是几」，不只报一句「不对」。
func TestModbusLrcTool(t *testing.T) {
	hex, frame := "01 03 00 00 00 02", ""
	tt := ui.NewTester(func() {
		ModbusLrcTool("lrc", &hex, &frame, ModbusLrcToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "LRC Copy")
	if got := tt.Clipboard(); got != "FA" {
		t.Errorf("lrc = %q, want FA", got)
	}
	click(t, tt, "Bytes with LRC Copy")
	if got := tt.Clipboard(); got != "01 03 00 00 00 02 FA" {
		t.Errorf("with = %q, want the payload plus the byte", got)
	}
	click(t, tt, "ASCII line Copy")
	if got := tt.Clipboard(); got != ":010300000002FA" {
		t.Errorf("line = %q, want the colon form without spaces", got)
	}
	find(t, tt, "the ASCII driver ends the line with CR and LF")
	// 载荷改一个字节，三行读数一起跟着换：只动一行的话抄走的是上一帧。
	click(t, tt, "Payload bytes")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("01060001000 3")
	tt.Frame()
	click(t, tt, "ASCII line Copy")
	if got := tt.Clipboard(); got != ":010600010003F5" {
		t.Errorf("line = %q, want the new payload with F5", got)
	}
	if hex != "01060001000 3" {
		t.Errorf("host payload = %q, want the typed string kept as-is", hex)
	}
	// 粘一整行对的进来（带冒号也要认）：两行数值相同，且那句「对得上」跟着出来。
	click(t, tt, "Frame to check")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(":010600010003F5")
	tt.Frame()
	click(t, tt, "Computed LRC Copy")
	if got := tt.Clipboard(); got != "F5" {
		t.Errorf("computed = %q, want F5 read off the pasted line", got)
	}
	click(t, tt, "LRC in the frame Copy")
	if got := tt.Clipboard(); got != "F5" {
		t.Errorf("in frame = %q, want the byte the frame carries", got)
	}
	find(t, tt, "the frame's LRC matches its bytes")
	// 把帧里那一位改错：报错那一行要说两个数，光说「不对」会让人去改载荷。
	click(t, tt, "Frame to check")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("01 06 00 01 00 03 F6")
	tt.Frame()
	find(t, tt, "F5 computed, F6 in the frame")
	missing(t, tt, "the frame's LRC matches its bytes")
	// 太短的一帧：不是「读不出」，是「连地址与校验都凑不齐」。
	click(t, tt, "Frame to check")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("01")
	tt.Frame()
	find(t, tt, "a frame needs at least an address and an LRC")
	missing(t, tt, "Computed LRC Copy")
	// 读不出字节的那一串：报「不是十六进制」，两格宿主都不动。
	click(t, tt, "Payload bytes")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	tt.Frame()
	find(t, tt, "not a hex byte string")
	if hex != "zz" || frame != "01" {
		t.Errorf("hosts = %q/%q, want both left as typed", hex, frame)
	}
	// 交回宿主改：读数得跟着走，那一行的错也得跟着重问。
	hex, frame = "0103", "01037C"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "LRC Copy")
	if got := tt.Clipboard(); got != "FC" {
		t.Errorf("lrc = %q, want FC for 01 03", got)
	}
	find(t, tt, "FC computed, 7C in the frame")
}

// 缺 label 或漏绑指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不算。
// 两格都空着也不该画读数——空载荷算出来的 00 不是任何一帧的校验值。
func TestModbusLrcToolGuards(t *testing.T) {
	hex, frame := "01", ""
	panics(t, "ModbusLrcTool without a label", func() {
		render(func() { ModbusLrcTool("", &hex, &frame, ModbusLrcToolOptions{}) })
	})
	panics(t, "ModbusLrcTool without a payload pointer", func() {
		render(func() { ModbusLrcTool("lrc", nil, &frame, ModbusLrcToolOptions{}) })
	})
	panics(t, "ModbusLrcTool without a frame pointer", func() {
		render(func() { ModbusLrcTool("lrc", &hex, nil, ModbusLrcToolOptions{}) })
	})
	hex, frame = "", ""
	tt := ui.NewTester(func() {
		ModbusLrcTool("lrc", &hex, &frame, ModbusLrcToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	missing(t, tt, "LRC Copy")
	missing(t, tt, "Computed LRC Copy")
	// 一句提示给了就画，没给就不占那一行。
	hex = "0103"
	tt2 := ui.NewTester(func() {
		ModbusLrcTool("lrc2", &hex, &frame, ModbusLrcToolOptions{Hint: "RTU uses a CRC instead"})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	find(t, tt2, "RTU uses a CRC instead")
}
