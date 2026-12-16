package notebook

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// 只打字、不做任何别的手势，停下满 debounce 就得把正文落到盘上。
//
// 自动保存那一趟原先锁在 notesChromeOnce 里，而它挂在 DynamicOn(rev) 上：1.0 的视图只装配一轮，
// 打字不推 rev，于是「认还在打字 / 认停下了」那段一次也没跑到——写满一整篇，盘上还是空的这一版，
// 直到切一次三态或换一篇才动。这一条只喂键盘，中间任何一次 rev 都不许有，否则测的是兜底那一条路。
func TestNoteAutosaveFlushesTypingAlone(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "边写边存", now)
	lib = noteTestBody(lib, one.ID, "开头那一句\n")
	openNoteStore(t, a, lib)
	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	tt.Type("，然后一路写下去")
	tt.Frame()

	// 还没停够节拍：这一趟一个字也不该动盘。
	tt.Advance(noteDebounce / 2)
	tt.Frame()
	if n, ok := a.noteLib.NoteByID(one.ID); !ok || strings.Contains(n.Body, "一路写下去") {
		t.Fatalf("离最后一次打字才半拍，库里就已经有那几个字了：%q", n.Body)
	}

	tt.Advance(noteDebounce)
	tt.Frame()
	n, ok := a.noteLib.NoteByID(one.ID)
	if !ok {
		t.Fatal("库里丢了这一篇")
	}
	if !strings.Contains(n.Body, "一路写下去") {
		t.Errorf("停下满 debounce 之后库里还是没有那几个字：%q", n.Body)
	}
}

// 打出一行标题，编辑那一半就得当场把它放大，不必切一次预览。
//
// 块切分与它的派生（标题字号、专注那一块、行号槽上的手柄）原先算在 rev 那一块里，于是刚敲下的
// 「# 」要等到下一次手势才变大——与本批修掉的大纲不更新是同一条缺口的另一张面孔。读的是编辑器
// 真正端出来的那一份行样式，不是宿主自己那份缓存，免得宿主记着「我设过了」而屏上没变也算过。
func TestNoteHeadingSizeFollowsTyping(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "边写边看格式", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n正文\n")
	openNoteStore(t, a, lib)
	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	d := a.noteDrafts[one.ID]
	st := d.state
	const headingLine = 3 // 那一篇的尾行：正文之后那个空行，标题要从第 0 列起才算
	st.GoTo(editor.Pos{Line: headingLine, Col: 0})
	tt.Frame()
	if got := st.Buffer.Line(headingLine); got != "" {
		t.Fatalf("第 %d 行不是空行（%q），标题会打在别的行上", headingLine, got)
	}
	tt.Type("# 新起的标题")
	tt.Frame()

	if !strings.HasPrefix(st.Buffer.Line(headingLine), "#") {
		t.Fatalf("那几个字没落在那一行上：%q", st.Buffer.Line(headingLine))
	}
	for _, s := range st.LineStyles() {
		if s.Line == headingLine && s.Font.Size > noteBaseFont {
			return
		}
	}
	t.Errorf("第 %d 行是一级标题，行样式里却没有比正文更大的字号：%+v", headingLine, st.LineStyles())
}

// 敲完「## 」那一行，工具条上那颗「标题」就得跟着改口。
//
// 那颗的名字（以及菜单里的对勾）原先与大纲、字号同锁在 rev 那一块里，于是刚把二级标题打完，
// 按钮还写着上一块的 Heading 1，要等一次推 rev 的手势才改口——与本批修掉的几条同一条缺口。
// 读的是屏幕上那行字，不是宿主自己记的块：只有「端出来的名字」改了才算跟上。
func TestNoteHeadingButtonRenamedByTyping(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "边写边看块名", now)
	lib = noteTestBody(lib, one.ID, "# 第一题\n\n正文\n")
	openNoteStore(t, a, lib)
	nw := newNoteWindow(a, View{Selected: one.ID})
	tt := ui.NewTester(nw.notesView, 900, 600)
	tt.Frame()

	// 光标开局落在第 0 行那一节上：这一条若不是「Heading 1」，下面那句就成了测另一件事。
	if !tt.HasExactText("Heading 1") {
		t.Fatalf("开场那颗没按光标所在的一级标题命名：%v", headingTriggerNames(tt))
	}
	d := a.noteDrafts[one.ID]
	d.state.GoTo(editor.Pos{Line: 3, Col: 0})
	tt.Frame()
	tt.Type("\n## 第二题")
	if !tt.HasExactText("Heading 2") {
		t.Errorf("打完一行二级标题，那颗还写着旧名字：%v", headingTriggerNames(tt))
	}
}

// headingTriggerNames 把这一帧里所有「Heading n」与「Plain Text」抄出来，只为让上面那条失败时
// 说得清屏幕上到底是什么，而不是空喊一句「没改口」。
func headingTriggerNames(tt *ui.Tester) []string {
	var out []string
	for _, s := range tt.Texts() {
		if s == "Plain Text" || strings.HasPrefix(s, "Heading ") {
			out = append(out, s)
		}
	}
	return out
}
