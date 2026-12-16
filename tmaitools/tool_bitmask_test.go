package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 位阵只认整字节，位序、掩码与名字都得按那几档算。
func TestBitHelpers(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 32}, {1, 8}, {8, 8}, {9, 16}, {24, 32}, {32, 32}, {64, 32},
	} {
		if got := bitWidth(tc.in); got != tc.want {
			t.Errorf("bitWidth(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		bits int
		want uint32
	}{
		{8, 0xFF}, {16, 0xFFFF}, {32, ^uint32(0)},
	} {
		if got := bitMask(tc.bits); got != tc.want {
			t.Errorf("bitMask(%d) = %#x, want %#x", tc.bits, got, tc.want)
		}
	}
	if !bitAt(0b1000, 3) || bitAt(0b1000, 2) || bitAt(0b1000, 40) || bitAt(0b1000, -1) {
		t.Errorf("bitAt disagrees with the mask: %v", bitAt(0b1000, 3))
	}
	if got := bitFlip(0b1010, 0); got != 0b1011 {
		t.Errorf("bitFlip(0b1010, 0) = %#b", got)
	}
	if got := bitFlip(0b1010, 40); got != 0b1010 {
		t.Errorf("bitFlip out of range changed the value to %#x", got)
	}
	// 越界的一位不该存在，也不该把值改掉。
	if got := bitsText(0x1FF, 8); got != "1111 1111" {
		t.Errorf("bitsText = %q, want the low byte only", got)
	}
	if got := bitsText(1, 16); got != "0000 0000 0000 0001" {
		t.Errorf("bitsText = %q, want it padded and grouped", got)
	}
	// 宿主给了语义名就用它，没给的那几位仍要有名字，否则点下去是一格无名方格。
	if got := bitName("bit", []string{"EN"}, 0); got != "EN" {
		t.Errorf("bitName = %q, want the host's word", got)
	}
	if got := bitName("bit", []string{"EN"}, 1); got != "bit 1" {
		t.Errorf("bitName = %q", got)
	}
	if got := bitName("位", nil, 9); got != "位 9" {
		t.Errorf("bitName = %q", got)
	}
}

// 点一格翻一位，读数抄的是屏上这一份，清零全置只动摆出来的那几位。
func TestBitmaskTool(t *testing.T) {
	value := uint32(0xA5)
	tt := ui.NewTester(func() {
		BitmaskTool("mask", &value, 8, []string{"EN", "TX", "RX"}, BitmaskToolOptions{})
	}, 460, 360)
	tt.Advance(300 * time.Millisecond)
	// 0xA5 = 1010 0101：第 0、2、5、7 位亮着，第 1 位（宿主叫 TX）灭着。
	find(t, tt, "1010 0101")
	click(t, tt, "TX")
	if value != 0xA7 {
		t.Errorf("value = %#x after setting TX, want 0xA7", value)
	}
	tt.Advance(50 * time.Millisecond)
	click(t, tt, "TX")
	if value != 0xA5 {
		t.Errorf("value = %#x after clearing TX again, want 0xA5", value)
	}
	// 没有语义名的那几位以「bit N」出现，第 7 位本来就亮着，点它是把它抹掉。
	click(t, tt, "bit 7")
	if value != 0x25 {
		t.Errorf("value = %#x after bit 7, want 0x25", value)
	}
	// 读数不是装配那一刻的快照：复制钮抄的得是刚改过的那一行。
	click(t, tt, "Hex Copy")
	if got := tt.Clipboard(); got != "25" {
		t.Errorf("clipboard = %q, want the hex row", got)
	}
	click(t, tt, "Dec Copy")
	if got := tt.Clipboard(); got != "37" {
		t.Errorf("clipboard = %q, want the decimal row", got)
	}
	// 全置只填这八位，第 8 位是宿主自己的标志，不能被这颗钮顺手抹了。
	value = 0x100
	tt.Advance(50 * time.Millisecond)
	click(t, tt, "Fill")
	if value != 0x1FF {
		t.Errorf("value = %#x after Fill, want the byte above kept", value)
	}
	click(t, tt, "Clear")
	if value != 0x100 {
		t.Errorf("value = %#x after Clear, want the byte above kept", value)
	}
	// 宿主从别处改了掩码，格子的亮暗跟着重写。
	value = 0xFF
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "1111 1111")
}

// 三十二位是四行八格，缺一颗都数不对。
func TestBitmaskToolWide(t *testing.T) {
	value := uint32(1 << 31)
	tt := ui.NewTester(func() {
		BitmaskTool("wide", &value, 0, nil, BitmaskToolOptions{})
	}, 460, 420)
	tt.Advance(300 * time.Millisecond)
	// 高位那行在上，行首写的是这一行左右两端那颗的位序。
	find(t, tt, "31–24")
	find(t, tt, "7–0")
	find(t, tt, "1000 0000 0000 0000 0000 0000 0000 0000")
	click(t, tt, "bit 4")
	if value != 1<<31|1<<4 {
		t.Errorf("value = %#x, want bit 4 added", value)
	}
}

// 没有 label 或没有那枚指针，就装不出一个认得的工具。
func TestBitmaskToolNeeds(t *testing.T) {
	v := uint32(1)
	panics(t, "no label", func() { render(func() { BitmaskTool("", &v, 8, nil, BitmaskToolOptions{}) }) })
	panics(t, "no value", func() { render(func() { BitmaskTool("mask", nil, 8, nil, BitmaskToolOptions{}) }) })
}
