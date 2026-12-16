package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// spaceEvery 从右分组，radixText 定四种写法的形状，parseRadix 要能把这些写法读回来。
func TestRadixTexts(t *testing.T) {
	for _, tc := range []struct {
		v    uint64
		base int
		want string
	}{
		{255, 2, "1111 1111"},
		{4095, 2, "1111 1111 1111"},
		{255, 8, "377"},
		{255, 16, "FF"},
		{65536, 16, "1 0000"},
		{1234567, 10, "1 234 567"},
		{1234567, 7, "1 234 567"}, // 认不得的基数退十进制，不停下来
		{0, 16, "0"},
	} {
		if got := radixText(tc.v, tc.base); got != tc.want {
			t.Errorf("radixText(%d, %d) = %q, want %q", tc.v, tc.base, got, tc.want)
		}
	}
	// 左边多出短尾的分组会随位数换切法，末位对齐才数得清。
	if got := spaceEvery("abcdefgh", 3); got != "ab cde fgh" {
		t.Errorf("spaceEvery = %q", got)
	}
	if got := spaceEvery("abc", 4); got != "abc" {
		t.Errorf("short text regrouped: %q", got)
	}
}

// parseRadix 认得自己写出去的那串字：贴回去不该报「不是数字」。
func TestParseRadix(t *testing.T) {
	for _, tc := range []struct {
		text  string
		base  int
		want  uint64
		badly bool
	}{
		{text: "ff", base: 16, want: 255},
		{text: "0xFF", base: 16, want: 255},
		{text: "F F", base: 16, want: 255},
		{text: "1 234", base: 10, want: 1234},
		{text: "0b1011", base: 2, want: 11},
		{text: "0o777", base: 8, want: 511},
		{text: "  42 ", base: 0, want: 42},
		{text: "0xFF", base: 10, badly: true}, // 十进制档贴前缀是打错了，报而不是猜
		{text: "", base: 16, badly: true},
		{text: "9", base: 8, badly: true},
		{text: "ZZ", base: 16, badly: true},
	} {
		got, err := parseRadix(tc.text, tc.base)
		if tc.badly {
			if err == nil {
				t.Errorf("parseRadix(%q, %d) = %d, want an error", tc.text, tc.base, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseRadix(%q, %d): %v", tc.text, tc.base, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseRadix(%q, %d) = %d, want %d", tc.text, tc.base, got, tc.want)
		}
	}
	// radixOf 与 indexOf 必须给同一个答案，否则按钮组高亮的进制不是输入框读的进制。
	// 越界的那几档也要对上：两边都得退到十进制，而不是一个退第一档一个认不出来。
	for _, b := range append(append([]int{}, radixBases...), 0, 7, -1, 32) {
		if got := radixBases[indexOf(radixBases, b)]; got != radixOf(b) {
			t.Errorf("indexOf(%d) picks %d, radixOf says %d", b, got, radixOf(b))
		}
	}
}

// 输入框、四行读数与宿主指针是同一个数：三条路都得对上。
func TestRadixTool(t *testing.T) {
	value, base := uint64(255), 10
	tt := ui.NewTester(func() {
		RadixTool("radix", &value, &base, RadixToolOptions{})
	}, 460, 400)
	tt.Advance(300 * time.Millisecond)

	for _, want := range []string{"1111 1111", "377", "FF"} {
		find(t, tt, want)
	}
	// 打完一串合法的数，值落进宿主，框里的字也换成规范形态。
	click(t, tt, "Value")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4096")
	tt.Frame()
	if value != 4096 {
		t.Errorf("value = %d, want 4096", value)
	}
	find(t, tt, "4 096")
	missing(t, tt, "not a whole number in this radix")
	// 非法的那串只报，不动值，也不动读数。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1F")
	tt.Frame()
	if value != 4096 {
		t.Errorf("value = %d after a bad entry, want it left at 4096", value)
	}
	find(t, tt, "not a whole number in this radix")
	// 换进制把框交给那一档：值没动，读数没动，但那句报错跟着清掉了。
	click(t, tt, "Hex")
	if value != 4096 {
		t.Errorf("value = %d after the radix switched, want 4096", value)
	}
	if base != 16 {
		t.Errorf("base = %d, want 16", base)
	}
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "4 096")
	missing(t, tt, "not a whole number in this radix")
	// 同一串字现在按十六进制读：小写贴进去，落回 255。焦点在按钮上，得先回框里。
	click(t, tt, "Value")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ff")
	tt.Frame()
	if value != 255 {
		t.Errorf("value = %d, want 255 read as hex", value)
	}
	// 宿主从别处改了数，框和读数都得跟着走。
	value = 15
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "1111")
	find(t, tt, "F")
	// 复制钮抄的正是屏上这一行，不是装配那一刻的旧值。
	click(t, tt, "Dec Copy")
	if got := tt.Clipboard(); got != "15" {
		t.Errorf("clipboard = %q, want the dec row", got)
	}
	// 宿主自己换进制，框里那串字得跟着换成那一档的写法。四行读数本来就不看进制，
	// 所以只有框本身能证明「宿主 → 镜像 → 框」这条链接通了。
	base = 2
	tt.Advance(50 * time.Millisecond)
	acc, ok := tt.AccessByRole(ui.RoleTextField, "Value")
	if !ok {
		t.Fatalf("no text field named %q among %q", "Value", tt.Texts())
	}
	if acc.Value != "1111" {
		t.Errorf("field reads %q, want it rewritten as binary", acc.Value)
	}
	// 宿主只改数、不动进制：这一回没有别的事件会替框重写，验的是值那条链。
	// 框与读数共用 radixText，所以那里也是四位一组。
	value = 31
	tt.Advance(50 * time.Millisecond)
	acc, _ = tt.AccessByRole(ui.RoleTextField, "Value")
	if acc.Value != "1 1111" {
		t.Errorf("field reads %q, want the host's new number", acc.Value)
	}
}

// 缺了 label 或指针就装不出一个认得的工具，装配期就停。
func TestRadixToolNeeds(t *testing.T) {
	v, b := uint64(1), 10
	panics(t, "no label", func() {
		render(func() { RadixTool("", &v, &b, RadixToolOptions{}) })
	})
	panics(t, "no value", func() {
		render(func() { RadixTool("radix", nil, &b, RadixToolOptions{}) })
	})
	panics(t, "no base", func() {
		render(func() { RadixTool("radix", &v, nil, RadixToolOptions{}) })
	})
}
