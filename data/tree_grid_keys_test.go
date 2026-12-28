package data

import (
	"fmt"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestTreeGridKeysCheckAndCopy 检查光标行上的空格与抄写：空格勾这一行连同它下面已知的
// 每一层，按住不放的自动重复不再翻一次；抄只抄摊在屏幕上的那几行——折叠着没画出来的
// 不算抄到了，而什么都没勾着时这一把键得原样还给宿主。
func TestTreeGridKeysCheckAndCopy(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "502", size: 11}, {id: "5060", size: 22}}},
		{id: "Drives", size: 3, kids: []gNode{{id: "C:", size: 40}, {id: "D:", size: 50}}},
	}
	open := ui.NewSet[string]("Ports")
	sel := ui.NewSet[string]()
	heard, rows := 0, -1
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			Selected: sel,
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Checked:  func() { heard++ },
			CopyText: func(items []gNode) string {
				rows = len(items)
				var b strings.Builder
				for _, it := range items {
					fmt.Fprintf(&b, "%s:%d\n", it.id, it.size)
				}
				return b.String()
			},
		})
	}, 500, 400)
	// 先让光标落在 502 上：没有光标行时这几个键本来就不该被接（折叠那一例已测过），
	// 但勾着的集合是空的——抄不出东西就不许写剪贴板，也不许多吃一次按键的声音。
	click(t, tt, "502")
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "" || rows != -1 {
		t.Fatalf("an empty selection copied %q (rows %d)", got, rows)
	}
	cues(t, before)
	// 空格只勾光标那一行：父行不进集合。
	before = baseline()
	tt.Key(0, ui.KeySpace)
	if sel.Len() != 1 || !sel.Has("502") {
		t.Fatalf("space left %v, want only 502", sel.PeekKeys())
	}
	if heard != 1 {
		t.Errorf("Checked ran %d times, want once", heard)
	}
	cues(t, before, sound.Toggle)
	// 自动重复不跟着翻：按住空格是列表的走路键，勾一次就该停在勾上的那一格。
	tt.KeyRepeat(0, ui.KeySpace)
	if sel.Len() != 1 || !sel.Has("502") {
		t.Fatalf("a repeated space changed the checks to %v", sel.PeekKeys())
	}
	// 勾父行：已知的孩子一起进来，这一枝算是整枝勾上了。
	click(t, tt, "Ports")
	before = baseline()
	tt.Key(0, ui.KeySpace)
	if !sel.Has("Ports") || !sel.Has("502") || !sel.Has("5060") || sel.Len() != 3 {
		t.Fatalf("space on the branch left %v", sel.PeekKeys())
	}
	cues(t, before, sound.Toggle)
	// 抄一次只响 pop：空格那一声 toggle 已经结清，别混进这一笔的对照组。
	before = baseline()
	tt.Key(ui.Cmd, ui.KeyC)
	if got, want := tt.Clipboard(), "Ports:2\n502:11\n5060:22\n"; got != want {
		t.Fatalf("the branch copied %q, want %q", got, want)
	}
	if rows != 3 {
		t.Errorf("CopyText got %d rows, want the three on screen", rows)
	}
	cues(t, before, sound.Pop)
	// Drives 折叠着：按账它整枝进了集合，但 C: 与 D: 没画出来，抄写不许替人摊开范围。
	click(t, tt, "Drives")
	tt.Key(0, ui.KeySpace)
	if sel.Len() != 6 {
		t.Fatalf("checking the shut branch left %v", sel.PeekKeys())
	}
	before = baseline()
	tt.Key(ui.Cmd, ui.KeyC)
	if got, want := tt.Clipboard(), "Ports:2\n502:11\n5060:22\nDrives:3\n"; got != want {
		t.Errorf("with a shut branch copied %q, want %q", got, want)
	}
	if rows != 4 {
		t.Errorf("CopyText got %d rows, want the four drawn ones", rows)
	}
	cues(t, before, sound.Pop)
	// 再按一次空格整枝退出去：到什么都没勾着时，那把键又不再写剪贴板。
	click(t, tt, "Ports")
	tt.Key(0, ui.KeySpace)
	click(t, tt, "Drives")
	tt.Key(0, ui.KeySpace)
	if sel.Len() != 0 {
		t.Fatalf("unchecking both branches left %v", sel.PeekKeys())
	}
	before = baseline()
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "Ports:2\n502:11\n5060:22\nDrives:3\n" {
		t.Errorf("an empty selection overwrote the clipboard with %q", got)
	}
	cues(t, before)
	quiet(t, tt)
}
