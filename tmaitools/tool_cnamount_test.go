package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 跨节的零、整与零分、四舍五入进位——这三处是手写大写金额最容易落笔错的地方。
func TestCNAmount(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"0", "零元整"},
		{"1", "壹元整"},
		{"9", "玖元整"},
		{"10", "壹拾元整"},
		{"1005", "壹仟零伍元整"},
		{"1200", "壹仟贰佰元整"}, // 节尾的零不写
		{"10000", "壹万元整"},  // 空掉的整节不写单位
		{"10001", "壹万零壹元整"},
		{"1000000", "壹佰万元整"},
		{"100000001", "壹亿零壹元整"}, // 中间整节为空
		{"123456789", "壹亿贰仟叁佰肆拾伍万陆仟柒佰捌拾玖元整"},
		{"0.05", "伍分"}, // 不足一元不写「零元」
		{"0.5", "伍角整"}, // 到角为止也要「整」
		{"100.5", "壹佰元伍角整"},
		{"100.05", "壹佰元零伍分"}, // 有分无角要补一颗零
		{"123456789.06", "壹亿贰仟叁佰肆拾伍万陆仟柒佰捌拾玖元零陆分"},
		{"1.005", "壹元零壹分"}, // 走字符串解析，浮点会把这三位数吃成 1.0049999…
		{"0.999", "壹元整"},   // 角分进满一元
		{"9.999", "壹拾元整"},  // 进位顺带把整数部分抬一位
		{"99.995", "壹佰元整"},
		{"1,234.5", "壹仟贰佰叁拾肆元伍角整"}, // 从表格里连千分位一起贴过来
		{" 12 _ 34 ", "壹仟贰佰叁拾肆元整"}, // 空格与下划线都不算内容
		{".5", "伍角整"},
		{"123456789012.99", "壹仟贰佰叁拾肆亿伍仟陆佰柒拾捌万玖仟零壹拾贰元玖角玖分"},
		{"-3.5", "负叁元伍角整"},
		{"-0", "零元整"}, // 负零没有金额可指，不挂「负」
		{"-0.05", "负伍分"},
	} {
		got, err := cnAmount(tc.in)
		if err != nil {
			t.Errorf("cnAmount(%q) failed: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("cnAmount(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// 读不出来的要报错并且不交半串：抄进单据的错数比空着更贵。
	for _, bad := range []string{"", "   ", "abc", "1e5", "1.2.3", "１２", "12,3xy",
		"1234567890123"} { // 十三位超出本件敢读的范围
		if got, err := cnAmount(bad); err == nil {
			t.Errorf("cnAmount(%q) = %q, want an error", bad, got)
		}
	}
	// 中文输入法那个句号当小数点用。
	if got, err := cnAmount("100。05"); err != nil || got != "壹佰元零伍分" {
		t.Errorf("cnAmount(\"100。05\") = %q, %v", got, err)
	}
	// 前导零不算位数：那是人手打出来的，不是十三位数。
	if got, err := cnAmount("0000000000001"); err != nil || got != "壹元整" {
		t.Errorf("cnAmount(leading zeros) = %q, %v", got, err)
	}
}

// 逐位那一档不解析数值，所以它比金额档宽：给什么翻什么。
func TestCNDigits(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"007", "零零柒"}, // 缩掉一位就对不回格子，所以前导零留着
		{"12.34", "壹贰点叁肆"},
		{"-1", "负壹"},
		{"1e5", "壹e伍"}, // 不解析，所以字母也不碰
		{"SN-00A", "SN负零零A"},
		{"你好", "你好"},
	} {
		if got := cnDigits(tc.in); got != tc.want {
			t.Errorf("cnDigits(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 进位只有一条竖式要守：翻过 9 才进，一路是 9 就长一位。
func TestCNDigitsInc(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", "1"},
		{"0", "1"},
		{"8", "9"},
		{"9", "10"},
		{"129", "130"},
		{"999", "1000"},
	} {
		if got := incDigits(tc.in); got != tc.want {
			t.Errorf("incDigits(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 两行读数一行解析一行不解析，所以报错的时候它们一个空着一个还写着。
func TestCNAmountTool(t *testing.T) {
	text := "100.05"
	tt := ui.NewTester(func() {
		CNAmountTool("amount", &text, CNAmountToolOptions{Hint: "Rounded to the fen."})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "壹佰元零伍分")
	find(t, tt, "壹零零点零伍") // 逐位那一行不带位置字，所以它是「壹零零」而不是「壹佰」
	find(t, tt, "Rounded to the fen.")
	click(t, tt, "Amount Copy")
	if got := tt.Clipboard(); got != "壹佰元零伍分" {
		t.Errorf("clipboard = %q, want the amount reading", got)
	}
	click(t, tt, "Digits Copy")
	if got := tt.Clipboard(); got != "壹零零点零伍" {
		t.Errorf("clipboard = %q, want the digit reading", got)
	}
	// 敲一串金额档读不出、逐位档照样能翻的进去：报错出现，金额那行留空，
	// 逐位那行不受影响——它是逐位对照表，不是解析器。
	click(t, tt, "Number")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("12ab")
	tt.Frame()
	find(t, tt, "not a number to read")
	missing(t, tt, "壹佰元零伍分")
	find(t, tt, "壹贰ab")
	// 改敲回一个数，报错那句该收回去。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("8")
	tt.Frame()
	missing(t, tt, "not a number to read")
	find(t, tt, "捌元整")
	// 大写串是抄去单据的，不能反过来盖掉人敲进去的那串数。
	if text != "8" {
		t.Errorf("host text = %q, want the readings not to write back", text)
	}
}

// 宿主给的字可以换；说明句不给就不画，报错句也归宿主。
func TestCNAmountToolWords(t *testing.T) {
	text := "9.999"
	tt := ui.NewTester(func() {
		CNAmountTool("amountw", &text, CNAmountToolOptions{
			Input:  "Money",
			Amount: "On the invoice",
			Bad:    "cannot read that",
		})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Money")
	missing(t, tt, "Number")
	click(t, tt, "On the invoice Copy")
	if got := tt.Clipboard(); got != "壹拾元整" {
		t.Errorf("clipboard = %q, want the carried amount", got)
	}
	// 默认那句「not a number to read」不该在换了字以后还留在屏上。
	missing(t, tt, "not a number to read")
	click(t, tt, "Money")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("x")
	tt.Frame()
	find(t, tt, "cannot read that")
}

// 没给标签或没给绑定，就装不出一个会跟着改的面板。
func TestCNAmountToolNeeds(t *testing.T) {
	text := "1"
	panics(t, "no label", func() {
		render(func() { CNAmountTool("", &text, CNAmountToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { CNAmountTool("amount", nil, CNAmountToolOptions{}) })
	})
}
