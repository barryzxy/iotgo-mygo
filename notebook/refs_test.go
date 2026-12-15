package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// 这一组测的是四站钩子的接线，不是任何一支应用的领域判断：库里没有「从站」这个概念，
// 只有「宿主说这一串算个数、这一串就不算」。所以桩子给的是最直的一条规则——@ 后面是数字
// 就算，`4x` 开头才算地址——要验的是本包会不会把钩子的答复画成点得动的东西、点下去会不会
// 原样送回去、以及那句落点的话有没有出现在这一扇窗口里。
// 判词本身（@3 是不是一个从站、落在哪一页）在宿主的 note_refs.go，那里另有它的测试。

// testSlaveScheme 与 testRegScheme 是桩子用的两个去处前缀。真宿主用的是 modbuscore 里那
// 两条常量（两个分支必须同一个口径），本包只把它们当成 opaque 字符串。
const (
	testSlaveScheme = "test-slave:"
	testRegScheme   = "test-reg:"
)

// refStubs 记下钩子被问了什么：一次点击到底把哪一串送了回来，只有钩子自己知道。
type refStubs struct {
	opened []string
}

// stubRefBook 接好四站钩子、并摆一篇写着那两式的笔记。open 决定「这一串归不归宿主管」，
// 测试要验的正是说了不管的那一次本包怎么处理（静默，而不是画一张空提示条）。
func stubRefBook(t *testing.T, body string, open func(dest string) bool) (*Book, *refStubs) {
	t.Helper()
	a := newTestApp(t)
	st := &refStubs{}
	a.o.Refs = RefHooks{
		Resolve: func(in parser.Inline) (string, bool) {
			// in.Text 带着那个前导符号（"@3"、"#40001"），所以下面先剔掉它：这一句本身就是
			// 接线要验的东西之一，宿主的判词里也有同样一行。
			switch in.Kind {
			case parser.Mention:
				if num := strings.TrimPrefix(in.Text, "@"); isAllDigits(num) {
					return testSlaveScheme + num, true
				}
			case parser.Reference:
				if addr := strings.TrimPrefix(in.Text, "#"); addr != "" {
					return testRegScheme + addr, true
				}
			}
			return "", false
		},
		CodeLink: func(code string) (string, bool) {
			if len(code) > 2 && code[:2] == "4x" {
				return testRegScheme + code, true
			}
			return "", false
		},
		Open: func(dest string) (bool, string) {
			st.opened = append(st.opened, dest)
			if open == nil || open(dest) {
				return true, "已跳到那一页"
			}
			return false, "这一串不该说话"
		},
		Preview: func(dest string) func(ui.Element) { return nil },
	}
	now := time.Now()
	lib, n := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, n.ID, "现场记录", now)
	lib = noteTestBody(lib, n.ID, body)
	openNoteStore(t, a, lib)
	return a, st
}

// refPreviewWin 把那一篇摊在阅读态下开一扇窗口，返回测试器与已推进的第一帧。
func refPreviewWin(t *testing.T, a *Book) (*Window, *ui.Tester) {
	t.Helper()
	id := a.noteLib.Notes[0].ID
	nw := newNoteWindow(a, View{Selected: id, Mode: noteModePreview})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()
	return nw, tt
}

// isAllDigits 是桩子的那一条「像不像一个从站号」。写成一行是为了让上面那四站读起来像
// 宿主的判词，而不是像一段解析器。
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// 钩子说 @3 算一个去处，正文里那三个字就得连成点得动的链接，点下去要把原文那一串送回
// 钩子，并把钩子交回的那句话画在这一扇窗口里：链接画成链接、话送到窗口，这两件事都是本包
// 的活——宿主只负责认字与措辞。
func TestNoteRefHookLinkClickRoutesAndSpeaks(t *testing.T) {
	a, st := stubRefBook(t, "先看 @3 那一台的告警。\n", nil)
	_, tt := refPreviewWin(t, a)

	if !clickLink(tt, "@3") {
		t.Fatalf("@3 is not drawn as a link although Resolve accepted it; screen text: %q", tt.Texts())
	}
	tt.Frame()
	if len(st.opened) != 1 || st.opened[0] != testSlaveScheme+"3" {
		t.Fatalf("the click reached the hook as %q, want %q", st.opened, testSlaveScheme+"3")
	}
	if !hasText(tt, "已跳到那一页") {
		t.Errorf("the sentence the hook handed back never showed up; screen text: %q", tt.Texts())
	}
}

// 钩子说不管的那一串要安静地放过：既不画提示条，也不算「点过了」。空串当成一句话画出来，
// 用户看见的就是一条什么都没有的横幅，而这一串本来就不归现场那两式管。
func TestNoteRefHookDecliningTheOpenStaysSilent(t *testing.T) {
	a, st := stubRefBook(t, "先看 @3 那一台的告警。\n", func(string) bool { return false })
	nw, tt := refPreviewWin(t, a)

	if !clickLink(tt, "@3") {
		t.Fatal("the link is there but the click found nothing to press")
	}
	tt.Frame()
	if len(st.opened) != 1 {
		t.Fatalf("the hook was called %d times, want once", len(st.opened))
	}
	if nw.toast != "" {
		t.Errorf("a declined dest still raised a toast: %q", nw.toast)
	}
	if hasText(tt, "这一串不该说话") {
		t.Errorf("handled=false drew its toast anyway: %q", tt.Texts())
	}
}

// 人名与裸数字不是链接：@hubot 是个人，`9600` 是某人抄下的一个波特率。钩子既然回了 false，
// 本包就得把它们留在正文里——一张读数表整排变蓝、点开又什么也说不清，是这功能最招人嫌的坏法。
func TestNoteRefHookRejectionKeepsPlainText(t *testing.T) {
	a, _ := stubRefBook(t, "@hubot 记下的是 `9600`，与 `4x40002` 两档。\n", nil)
	_, tt := refPreviewWin(t, a)

	for _, word := range []string{"@hubot", "9600"} {
		if clickLink(tt, word) {
			t.Errorf("%s became a link although the hook declined it", word)
		}
	}
	if !clickLink(tt, "4x40002") {
		t.Errorf("a code the hook accepted is not clickable; screen text: %q", tt.Texts())
	}
}

// hasText 问这一帧的画面里有没有一句等于 text 的文字。提示条是画上去的一句话，读屏树里
// 也留了名，所以按文字认比抠像素稳。
func hasText(tt *ui.Tester, text string) bool {
	for _, one := range tt.Texts() {
		if one == text {
			return true
		}
	}
	return false
}
