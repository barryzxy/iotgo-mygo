package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 一格里的「03」与「0x03」必须读成同一个数：手册写前者、抓包窗口写后者，
// 而把 03 当八进制或当字面量拒掉都会让人以为自己那格填错了。
func TestModbusByteParse(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"3", 3}, {"03", 3}, {" 3 ", 3}, {"0x03", 3}, {"0X3", 3}, {"16", 16},
		{"0x10", 16}, {"131", 131}, {"0x83", 131}, {"255", 255}, {"0xff", 255},
	} {
		got, err := mbByte(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("mbByte(%q) = %d, %v, want %d", tc.in, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "  ", "ab", "256", "0x1FF", "3.5", "-1", "0x"} {
		if got, err := mbByte(bad); err == nil {
			t.Errorf("mbByte(%q) = %d, want an error", bad, got)
		}
	}
}

// 高位置着的那半不是新码：0x83 说的是「3 的异常响应」，查名字要查到底下那一码。
// 表里没定义的 0 与那两段用户自定义号一律认不得，宁可报一句也不给一个像模像样的名字。
func TestModbusRow(t *testing.T) {
	for _, tc := range []struct {
		in    int
		base  int
		known bool
	}{
		{3, 3, true}, {131, 3, true}, {0x10, 16, true}, {23, 23, true},
		{0, 0, false}, {42, 42, false}, {72, 72, false}, {128, 0, false}, {200, 72, false},
	} {
		if got := mbBase(tc.in); got != tc.base {
			t.Errorf("mbBase(%d) = %d, want %d", tc.in, got, tc.base)
		}
		if got := mbRow(tc.base) != nil; got != tc.known {
			t.Errorf("mbRow(%d) present = %v, want %v", tc.base, got, tc.known)
		}
	}
	// 读写那一码的两个数各归各的：只存一个就会把「一次能写几个」报成读的那个数。
	row := mbRow(23)
	if row == nil || row.Max != 121 || row.MaxRead != 125 {
		t.Errorf("the read/write code = %+v, want 125 read and 121 written", row)
	}
	// 表要按号排：那一排钮的次序与以后要加的码都指着这个不变式。
	all := ModbusFunctions()
	for i := 1; i < len(all); i++ {
		if all[i-1].Code >= all[i].Code {
			t.Errorf("row %d is out of order: %d after %d", i, all[i].Code, all[i-1].Code)
		}
	}
}

// 面板那一路要钉的是换码会连着改五行读数、高位置着时那句说明跟着出来，
// 以及宿主改了码时框里那串字要跟着回写——只问宿主会让面板顶着一句没人敲过的「0x」。
func TestModbusFcTool(t *testing.T) {
	code := 3
	tt := ui.NewTester(func() {
		ModbusFcTool("fc", &code, ModbusFcToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Byte Copy")
	if got := tt.Clipboard(); got != "0x03" {
		t.Errorf("byte = %q, want the hex form of the default code", got)
	}
	click(t, tt, "Name Copy")
	if got := tt.Clipboard(); got != "Read Holding Registers" {
		t.Errorf("name = %q, want the code 3 row", got)
	}
	click(t, tt, "Data area Copy")
	if got := tt.Clipboard(); got != "Holding registers (4x)" {
		t.Errorf("area = %q, want the 4x table", got)
	}
	click(t, tt, "Per request Copy")
	if got := tt.Clipboard(); got != "125 per request" {
		t.Errorf("limit = %q, want the register count of a read", got)
	}
	// 换到 16：写多个线圈与写多个寄存器各有限制，那一行要跟着换成 123。
	click(t, tt, "16")
	if code != 16 {
		t.Errorf("host code = %v, want the picker to write back", code)
	}
	click(t, tt, "Per request Copy")
	if got := tt.Clipboard(); got != "123 per request" {
		t.Errorf("limit = %q, want the write limit", got)
	}
	// 读写那一码有两个数，所以走另一句格式：只报一个会把写的限制说成读的。
	click(t, tt, "Function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("23")
	tt.Frame()
	click(t, tt, "Per request Copy")
	if got := tt.Clipboard(); got != "125 read, 121 written" {
		t.Errorf("limit = %q, want both counts", got)
	}
	// 填 0x83：查到的仍是 3 的名字，但要多一句「那是异常响应」，且十进制那行读 131。
	// 上一步点的是复制钮，焦点不在框里，得先敲回去。
	click(t, tt, "Function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x83")
	tt.Frame()
	click(t, tt, "Decimal Copy")
	if got := tt.Clipboard(); got != "131" {
		t.Errorf("decimal = %q, want the byte as typed, not the base code", got)
	}
	find(t, tt, "the high bit is set, so this is the exception response of that code")
	// 没定义的码报的是「表里没有」，不是「读不出」：42 读得出一个字节，改的号码不是写法。
	click(t, tt, "Function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42")
	tt.Frame()
	find(t, tt, "no such function code in the standard")
	missing(t, tt, "Name Copy")
	if code != 42 {
		t.Errorf("host code = %v after an undefined byte, want it written", code)
	}
	// 那格读到一半：报「读不出一个字节」，宿主与已有的读数都不动。
	click(t, tt, "Function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x")
	tt.Frame()
	find(t, tt, "not a byte (3, 03, 0x03)")
	if code != 42 {
		t.Errorf("host code = %v after a bad draft, want it left alone", code)
	}
	// 交回宿主改：框里顶着一串「0x」不行，得回写成规范形态。
	code = 4
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Name Copy")
	if got := tt.Clipboard(); got != "Read Input Registers" {
		t.Errorf("name = %q, want the host's code 4", got)
	}
	acc, ok := tt.AccessByRole(ui.RoleTextField, "Function code")
	if !ok {
		t.Fatalf("no text field named %q among %q", "Function code", tt.Texts())
	}
	if acc.Value != "4" {
		t.Errorf("field reads %q, want the host's number written back", acc.Value)
	}
}

// 缺 label 或漏绑指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不算。
// 零值退 3 也要钉：宿主第一次打开时目录里的码是零，那不是一个功能码。
func TestModbusFcToolGuards(t *testing.T) {
	code := 3
	panics(t, "ModbusFcTool without a label", func() {
		render(func() { ModbusFcTool("", &code, ModbusFcToolOptions{}) })
	})
	panics(t, "ModbusFcTool without a bound pointer", func() {
		render(func() { ModbusFcTool("fc", nil, ModbusFcToolOptions{}) })
	})
	code = 0
	tt := ui.NewTester(func() {
		ModbusFcTool("fc", &code, ModbusFcToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	if code != 3 {
		t.Errorf("host code = %v, want the unset value clamped to a code with a name", code)
	}
	// 宿主给了个越界的号：面板不画读数，但也不把人刚填的数抹掉。
	code = 200
	tt2 := ui.NewTester(func() {
		ModbusFcTool("fc", &code, ModbusFcToolOptions{})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	click(t, tt2, "Decimal Copy")
	if got := tt2.Clipboard(); got != "200" {
		t.Errorf("decimal = %q, want the byte kept as typed", got)
	}
	missing(t, tt2, "Data area Copy")
}
