package notebook

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/ui"
)

// 空状态本来压根画不出来：data.Tree 只在「一个 item 都没有」时才叫 Empty，而开了分区那一档
// 以后 Flatten 永远先发本 app 那一行（刚建库时那一档也得露面），于是列表恒为非空，treeEmpty
// 那三档全成了死码——一本没动笔的笔记只顶着个孤零零的分区名。现在改由 tree 自己按「这一棵里
// 还有没有东西」判，三档才都说得出自己的话；而把人唯一那一档折掉那一格不算空，否则一次折叠
// 就把整棵换成一句「没有笔记」。
func TestEmptyStateShowsThroughThePartitionLayer(t *testing.T) {
	// 一篇都没有：要的是那句「没动笔」，而不是一个塌着的分区名。
	bare := newTestApp(t)
	openNoteStore(t, bare, notes.Library{Version: notes.Version})
	bt := ui.NewTester(newNoteWindow(bare, View{}).notesView, 900, 600)
	bt.Frame()
	if counted(bt, "Write one with the plus above.") != 1 {
		t.Error("一本都没写过时没说清该往上加一篇")
	}

	// 有货，但搜不到：说的是「这一串字没命中」，不是「没有笔记」。
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "网关接线", now)
	lib = notes.SetAppSource(lib, one.ID, testAppName, now)
	openNoteStore(t, a, lib)
	tt := ui.NewTester(newNoteWindow(a, View{Query: "对不上"}).notesView, 900, 600)
	tt.Frame()
	if counted(tt, "No note matches what you typed.") != 1 {
		t.Error("搜不到时没把这棵空的原因说在搜索上")
	}

	// 库里确实有东西，只是这一帧那一档是折着的：那一棵必须还在（行还在，只是不摊开孩子）。
	folded := newNoteWindow(a, View{Parts: []string{testAppName}})
	ft := ui.NewTester(folded.notesView, 900, 600)
	ft.Frame()
	if counted(ft, "Write one with the plus above.") != 0 {
		t.Error("只是把分区折上了，却说成了「一本还没写过」")
	}
	if counted(ft, testAppName) != 1 {
		t.Error("折着的那一档整行没了——那一棵被换成空状态了")
	}
}
