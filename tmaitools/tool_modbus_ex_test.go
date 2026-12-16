package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 表要认得规范里那九个，还要认不得保留位与厂商扩展：07 与 09 空着、40 起各家自己填，
// 把它们算成「有定义」就等于替厂商编规范。
func TestModbusExTable(t *testing.T) {
	for _, code := range []int{1, 2, 3, 4, 5, 6, 8, 10, 11} {
		row := mbExRow(code)
		if row == nil || row.Code != code || row.Name == "" || row.Cause == "" {
			t.Errorf("exception %d = %+v, want a row with a name and a cause", code, row)
		}
	}
	for _, code := range []int{0, 7, 9, 12, 40, 255} {
		if row := mbExRow(code); row != nil {
			t.Errorf("exception %d = %+v, want it undefined", code, row)
		}
	}
	all := ModbusExceptions()
	for i := 1; i < len(all); i++ {
		if all[i-1].Code >= all[i].Code {
			t.Errorf("row %d is out of order: %d after %d", i, all[i].Code, all[i-1].Code)
		}
	}
	// 那一排钮只能是撞得上的那几个：把网关那两颗塞进去会让一排宽过面板。
	if len(mbExCommon) != 6 {
		t.Errorf("common row has %d buttons, want the six on the serial link", len(mbExCommon))
	}
	for _, n := range mbExCommon {
		if mbExRow(n) == nil {
			t.Errorf("common button %d has no row", n)
		}
	}
}

// 回帧那两个字节是最容易写反的东西：高位置在功能码上而不是异常码上，
// 而 0x05 那一条例外——它回的和请求一模一样，看着像成功。
func TestModbusExRead(t *testing.T) {
	got := mbExOf(3, 2, ModbusExToolOptions{})
	if got.head != "0x83" || got.reply != "83 02" {
		t.Errorf("reply of 3/2 = %q %q, want 0x83 and 83 02", got.head, got.reply)
	}
	if got.name != "Illegal Data Address" || got.note != "" {
		t.Errorf("row 2 = %+v, want the name and no note", got)
	}
	// 码本身高位就置着（有人会把回帧的功能字节再交给这一件）：|0x80 是幂等的。
	if again := mbExOf(0x83, 2, ModbusExToolOptions{}); again.head != "0x83" || again.reply != "83 02" {
		t.Errorf("reply from an already-flagged code = %q %q, want it unchanged", again.head, again.reply)
	}
	// 两句说明各跟一码：5 要说「别把回帧当成功」，10 与 11 要说「报错的不是从站」。
	o := ModbusExToolOptions{Echo: "echo", Gateway: "gateway"}
	if got := mbExOf(6, 5, o); got.note != "echo" || got.reply != "86 05" {
		t.Errorf("acknowledge = %+v, want the echo note", got)
	}
	for _, ex := range []int{10, 11} {
		if got := mbExOf(16, ex, o); got.note != "gateway" {
			t.Errorf("exception %d = %+v, want the gateway note", ex, got)
		}
	}
	if got := mbExOf(3, 6, o); got.note != "" {
		t.Errorf("busy = %+v, want no note", got)
	}
	// 表里没有这一码就整个不算：只报得出首字节的面板会让人以为后半截也认得。
	if got := mbExOf(3, 9, o); got.ok {
		t.Errorf("reserved code 9 = %+v, want no reading", got)
	}
	// 换词只换名字与成因，两个字节是数，不该跟着语言走。
	terms := map[string]string{"Illegal Data Address": "地址越界"}
	if got := mbExOf(3, 2, ModbusExToolOptions{Terms: terms}); got.name != "地址越界" || got.reply != "83 02" {
		t.Errorf("with terms = %+v, want the name swapped and the bytes left alone", got)
	}
}

// 面板要钉的是两格连着算：只问异常码的话，把 03 换成 10 时那四行会停在上一帧上。
func TestModbusExTool(t *testing.T) {
	fc, ex := 3, 2
	tt := ui.NewTester(func() {
		ModbusExTool("ex", &fc, &ex, ModbusExToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Byte Copy")
	if got := tt.Clipboard(); got != "0x83" {
		t.Errorf("byte = %q, want the flagged function byte", got)
	}
	click(t, tt, "Reply bytes Copy")
	if got := tt.Clipboard(); got != "83 02" {
		t.Errorf("reply = %q, want the two bytes after the slave address", got)
	}
	click(t, tt, "Name Copy")
	if got := tt.Clipboard(); got != "Illegal Data Address" {
		t.Errorf("name = %q, want the code 2 row", got)
	}
	click(t, tt, "Typical cause Copy")
	if got := tt.Clipboard(); got != "the address is outside the slave's table" {
		t.Errorf("cause = %q, want the code 2 cause", got)
	}
	// 换到 05：回帧跟着变，那句「别把回帧当成功」也得跟着出来。
	click(t, tt, "05")
	if ex != 5 {
		t.Errorf("host exception = %v, want the picker to write back", ex)
	}
	find(t, tt, "an ACK comes back as the request itself, same code and same data")
	click(t, tt, "Reply bytes Copy")
	if got := tt.Clipboard(); got != "83 05" {
		t.Errorf("reply = %q, want the new pair", got)
	}
	// 码那一格换成 0x10：帧首字节跟着走，异常码那格不该被牵动。
	click(t, tt, "Failed function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x10")
	tt.Frame()
	if fc != 16 {
		t.Errorf("host function = %v, want the byte read as hex", fc)
	}
	click(t, tt, "Byte Copy")
	if got := tt.Clipboard(); got != "0x90" {
		t.Errorf("byte = %q, want 16 with the high bit set", got)
	}
	// 异常码填成保留位：报的是「表里没有」，且四行读数撤掉而不是停在上一码上。
	click(t, tt, "Exception code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x09")
	tt.Frame()
	find(t, tt, "no such exception code in the standard")
	missing(t, tt, "Name Copy")
	if ex != 9 {
		t.Errorf("host exception = %v, want the parsed byte written", ex)
	}
	// 半途的那串字：报「读不出一个字节」，两格宿主都不动。
	click(t, tt, "Failed function code")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("0x")
	tt.Frame()
	find(t, tt, "not a byte (3, 03, 0x03)")
	if fc != 16 {
		t.Errorf("host function = %v after a bad draft, want it left alone", fc)
	}
	// 交回宿主改：框里顶着一串「0x」不行，得回写成规范形态。
	fc, ex = 6, 11
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Name Copy")
	if got := tt.Clipboard(); got != "Gateway Target No Response" {
		t.Errorf("name = %q, want the host's code 11", got)
	}
	find(t, tt, "these two come from the gateway, not from the slave behind it")
	acc, ok := tt.AccessByRole(ui.RoleTextField, "Failed function code")
	if !ok {
		t.Fatalf("no text field named %q among %q", "Failed function code", tt.Texts())
	}
	if acc.Value != "6" {
		t.Errorf("field reads %q, want the host's number written back", acc.Value)
	}
}

// 缺 label 或漏绑任一指针对应的都是「面板永远答不上话」那一类错：它不崩，只是安静地不算。
// 两个零值退 0x03 与 0x02 也要钉：开局空着的两格既没有码也没有异常。
func TestModbusExToolGuards(t *testing.T) {
	fc, ex := 3, 2
	panics(t, "ModbusExTool without a label", func() {
		render(func() { ModbusExTool("", &fc, &ex, ModbusExToolOptions{}) })
	})
	panics(t, "ModbusExTool without a function pointer", func() {
		render(func() { ModbusExTool("ex", nil, &ex, ModbusExToolOptions{}) })
	})
	panics(t, "ModbusExTool without an exception pointer", func() {
		render(func() { ModbusExTool("ex", &fc, nil, ModbusExToolOptions{}) })
	})
	fc, ex = 0, 0
	tt := ui.NewTester(func() {
		ModbusExTool("ex", &fc, &ex, ModbusExToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	if fc != 3 || ex != 2 {
		t.Errorf("host pair = %d/%d, want 3/2 so the panel starts with a name", fc, ex)
	}
	// 没定义的异常码：宁可一行不画，也不画一行「看着像」的回帧。
	ex = 99
	tt2 := ui.NewTester(func() {
		ModbusExTool("ex2", &fc, &ex, ModbusExToolOptions{})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	missing(t, tt2, "Reply bytes Copy")
	find(t, tt2, "no such exception code in the standard")
	// 一句提示由宿主给就画，没给就不占那一行。
	fc, ex = 3, 2
	tt3 := ui.NewTester(func() {
		ModbusExTool("ex3", &fc, &ex, ModbusExToolOptions{Hint: "reserved slots stay out"})
	}, 560, 640)
	tt3.Advance(300 * time.Millisecond)
	find(t, tt3, "reserved slots stay out")
}
