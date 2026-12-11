package notebook

import (
	"testing"
)

// seedBook 建一本「宿主给了数据目录、也给了要种的正文」的笔记，专门走 notesBind 那一趟：
// 种更新说明只发生在第一次绑定上，而测试助手里那一条 openNoteStore 是直接把库摆好的，
// 绕过了绑定，摸不到这一段。
func seedBook(t *testing.T, dir, body string) *Book {
	t.Helper()
	b := newTestApp(t)
	b.o.Dir = func() string { return dir }
	b.o.SeedBody = body
	return b
}

// 没给正文就是不种：空正文种进库里是一篇空着的「更新说明」，而 flag 一落下就再没人来清它。
func TestNoteSeedSkipsAnEmptyBody(t *testing.T) {
	b := seedBook(t, t.TempDir(), "")
	if got := len(b.noteLibrary().Notes); got != 0 {
		t.Fatalf("an empty SeedBody seeded %d notes", got)
	}
	if _, found, _ := b.kvGet(KeySeededRelease); found {
		t.Fatal("the seeded flag went down although nothing was seeded")
	}
}

// 种一次就种一篇，标题走词条表；换一本同目录的库（那是另一个 app 的 KV，flag 不在它那儿）
// 也不该种第二篇——库里共享的是正文，各 app 记的是自己种过没有。
func TestNoteSeedWritesOneReleaseNote(t *testing.T) {
	const body = "这一版把笔记本收进了库。\n"
	dir := t.TempDir()
	lib := seedBook(t, dir, body).noteLibrary()
	if len(lib.Notes) != 1 {
		t.Fatalf("the first bind seeded %d notes, want one", len(lib.Notes))
	}
	if lib.Notes[0].Title != "Release Notes" {
		t.Fatalf("the seeded note is titled %q", lib.Notes[0].Title)
	}
	if lib.Notes[0].Body != body {
		t.Fatalf("the seeded note carries %q", lib.Notes[0].Body)
	}
	// 第二本：同一个目录，一块干净的 KV（flag 没落下），靠正文哈希认出库里已经有这一篇。
	if got := len(seedBook(t, dir, body).noteLibrary().Notes); got != 1 {
		t.Fatalf("a second book on the same directory seeded up to %d notes, want one", got)
	}
}
