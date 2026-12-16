package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 三种自己定的写法各有一处会写歪：翻不动的字符算哪一种、撇号算不算词内、
// 缩写里那个点算不算句终。全大写与全小写走 strings，不在这里重测。
func TestCaseHelpers(t *testing.T) {
	for _, tc := range []struct{ in, swap, title, sentence string }{
		{"", "", "", ""},
		{"A", "a", "A", "A"},
		{"hello WORLD", "HELLO world", "Hello World", "Hello world"},
		{"HELLO WORLD", "hello world", "Hello World", "Hello world"},
		// 撇号要留在词内：把它当词界就会写成「It'S」。
		{"it's a TEST", "IT'S A test", "It's A Test", "It's a test"},
		// 数字也连着词，所以「2nd」不会被抬成「2Nd」。
		{"v2b beta", "V2B BETA", "V2b Beta", "V2b beta"},
		// 带音标的字母要翻得动，翻不动的符号原样留着。
		{"éA1 b", "Éa1 B", "Éa1 B", "Éa1 b"},
		// 汉字本身没有大小写，四档都该把「你好」交回原样。
		{"你好", "你好", "你好", "你好"},
	} {
		if got := swapCase(tc.in); got != tc.swap {
			t.Errorf("swapCase(%q) = %q, want %q", tc.in, got, tc.swap)
		}
		if got := titleCase(tc.in); got != tc.title {
			t.Errorf("titleCase(%q) = %q, want %q", tc.in, got, tc.title)
		}
		if got := sentenceCase(tc.in); got != tc.sentence {
			t.Errorf("sentenceCase(%q) = %q, want %q", tc.in, got, tc.sentence)
		}
	}
	// 句界的判据是「点后头真的空了」，否则缩写会被拆成两句、省略号会连开三句。
	for _, tc := range []struct{ in, want string }{
		{"e.g. foo", "E.g. Foo"},
		{"what? yes!", "What? Yes!"},
		{"wait...", "Wait..."},
		// 一句以数字开头也算起了头，后面那个词仍要抬起来。
		{"1. hello", "1. Hello"},
		// 句号后头不空格（中文那种写法）就不重开一句。
		{"第一句。第二句", "第一句。第二句"},
	} {
		if got := sentenceCase(tc.in); got != tc.want {
			t.Errorf("sentenceCase(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 五档并排是这一件的全部主张：五份读数各自现算，且都不写回宿主。
func TestCaseTool(t *testing.T) {
	text := "hello WORLD 2 you"
	tt := ui.NewTester(func() { CaseTool("case", &text, CaseToolOptions{}) }, 560, 520)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "HELLO WORLD 2 YOU")
	find(t, tt, "hello world 2 you")
	find(t, tt, "HELLO world 2 YOU")
	find(t, tt, "Hello World 2 You")
	find(t, tt, "Hello world 2 you")
	// 每颗钮抄的正是它那一行：五份读数各不一样，抄错了行就等于没抄。
	click(t, tt, "Swap Copy")
	if got := tt.Clipboard(); got != "HELLO world 2 YOU" {
		t.Errorf("clipboard = %q, want the swapped reading", got)
	}
	click(t, tt, "Sentence Copy")
	if got := tt.Clipboard(); got != "Hello world 2 you" {
		t.Errorf("clipboard = %q, want the sentence reading", got)
	}
	// 宿主在别处改了草稿：五档要跟着换，轮询一 tick 就该看到。
	text = "GOODBYE all"
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "goodbye ALL")
	find(t, tt, "Goodbye All")
	missing(t, tt, "HELLO WORLD 2 YOU")
	// 敲进去的原话不能被某一档读数盖掉——转完还想再转下一档。
	if text != "GOODBYE all" {
		t.Errorf("host text = %q, want the readings not to write back", text)
	}
}

// 五行的标签与那颗钮的字都归宿主；没给说明这一件本来就不摆说明。
func TestCaseToolWords(t *testing.T) {
	text := "a B"
	tt := ui.NewTester(func() {
		CaseTool("casew", &text, CaseToolOptions{
			Input:    "Draft",
			Sentence: "Sentence case",
			Copy:     "Grab",
		})
	}, 560, 520)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Draft")
	missing(t, tt, "Text")
	// 被换掉的那一行按新名字找得到，其余四行仍是默认那五个字。
	find(t, tt, "Swap")
	click(t, tt, "Sentence case Grab")
	if got := tt.Clipboard(); got != "A b" {
		t.Errorf("clipboard = %q, want the sentence reading", got)
	}
	// Copy 是五行共用的那颗钮的字，所以换掉它以后没有一行还叫「Copy」。
	click(t, tt, "UPPER Grab")
	if got := tt.Clipboard(); got != "A B" {
		t.Errorf("clipboard = %q, want the upper reading", got)
	}
	missing(t, tt, "UPPER Copy")
}

// 没给标签或没给绑定，就装不出一个能改的转换面板。
func TestCaseToolNeeds(t *testing.T) {
	text := "a B"
	panics(t, "no label", func() {
		render(func() { CaseTool("", &text, CaseToolOptions{}) })
	})
	panics(t, "no text", func() {
		render(func() { CaseTool("case", nil, CaseToolOptions{}) })
	})
}
