package notes

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// saveOne 建一篇并落盘，返回库与那一篇。测试里九个用例都要走这一步，摊成一个 helper
// 而不是各写三行：漂移的从来不是断言，是准备现场那几行。
func saveOne(t *testing.T, root, title, body string) (Library, Note) {
	t.Helper()
	s := NewStore(root, "")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	next, one := NewNote(lib, "", testNow)
	next = SetTitle(next, one.ID, title, testNow)
	next = SetBody(next, one.ID, body, testNow)
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	return saved, one
}

// TestFileIsTheBodyTruth 钉整个设计的底线：正文在 notes/ 的 .md 里，library.json 只有
// 索引。索引里再存一份正文就有两个真本，而「谁盖谁」早晚要出事故。
func TestFileIsTheBodyTruth(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "端口清单", "10.0.0.8 用 502")
	n, _ := lib.NoteByID(one.ID)
	if n.External != ExternalRel(Layout{}, "端口清单", one.ID) {
		t.Fatalf("External 该由标题与 ID 推出：%q", n.External)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(n.External)))
	if err != nil {
		t.Fatal(err)
	}
	if want := "# 端口清单\n\n10.0.0.8 用 502"; string(raw) != want {
		t.Fatalf("文件内容不对：\n got %q\nwant %q", raw, want)
	}
	if n.Baseline != Hash(string(raw)) {
		t.Fatalf("Baseline 要对着已落盘的那一份：%q vs %q", n.Baseline, Hash(string(raw)))
	}
	index, err := os.ReadFile(filepath.Join(root, IndexName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(index), `"body"`) {
		t.Fatalf("索引里不该有正文：%s", index)
	}
	// 内存快照里带着正文（UI 每帧都要读它），只有落盘那一步剥掉。
	if n.Body != "10.0.0.8 用 502" {
		t.Fatalf("快照里的正文不能丢：%q", n.Body)
	}
}

// TestRefreshAdoptsExternalEdit 钉双向真本的读方向：外部编辑器改了那支文件，应用侧
// 没动过它，就直接跟盘走——标题也一起（首行 H1 是这篇的题）。
func TestRefreshAdoptsExternalEdit(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "旧题", "旧正文")
	n, _ := lib.NoteByID(one.ID)
	path := filepath.Join(root, filepath.FromSlash(n.External))
	edited := "# 新题\n\n盘上写的正文"
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	// 另一个 app 的名字改成与新题一致，否则下一次保存会把它当成改标题去重命名。
	fresh := NewStore(root, "")
	got, err := fresh.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	one2, ok := got.NoteByID(one.ID)
	if !ok {
		t.Fatal("外部改动之后这一篇反倒没了")
	}
	if one2.Title != "新题" || one2.Body != "盘上写的正文" {
		t.Fatalf("没采纳磁盘那份：(%q, %q)", one2.Title, one2.Body)
	}
	if one2.Baseline != Hash(edited) {
		t.Fatal("Baseline 没跟着刷成盘上那一版")
	}
	if ev := fresh.TakeEvents(); ev.Adopted != 1 {
		t.Fatalf("要说一次外部改动，实际 %+v", ev)
	}
	// 采纳之后索引里存的 Baseline 必须已经是新的：否则下一次保存会把同一份内容
	// 再当成一次冲突，凭空多留一支恢复副本。
	again := NewStore(root, "")
	second, err := again.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if ev := again.TakeEvents(); ev.Adopted != 0 {
		t.Fatalf("第二遍读盘不该再说一次外部改动：%+v（索引 %#v）", ev, second.Notes[0])
	}
}

// TestSaveKeepsRecoveryCopyOnBothChanged 钉两边都改过同一篇：以本进程为准写出，
// 但盘上那一份留成恢复副本——不悄悄丢稿，也不弹模态拦人。
func TestSaveKeepsRecoveryCopyOnBothChanged(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "清单", "第一版")
	n, _ := lib.NoteByID(one.ID)
	path := filepath.Join(root, filepath.FromSlash(n.External))

	s := NewStore(root, "")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	// 人在外部编辑器里写了一版，而我们手上也有一版没落盘。
	if err := os.WriteFile(path, []byte("# 清单\n\n盘上那一版"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 基准还是盘上那一版之前的（Load 时它是旧的），所以这次保存必须认成冲突。
	next := SetBody(s.Snapshot(), one.ID, "应用里那一版", testNow)
	if _, err := s.Save(next); err != nil {
		t.Fatal(err)
	}
	ev := s.TakeEvents()
	if ev.Conflicts != 1 {
		t.Fatalf("该报一次冲突：%+v", ev)
	}
	kept, _ := s.Snapshot().NoteByID(one.ID)
	if kept.Body != "应用里那一版" {
		t.Fatalf("两边都改过要以本进程为准：%q", kept.Body)
	}
	var copies []string
	entries, err := os.ReadDir(filepath.Join(root, NotesDirName))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), recoveryPrefix) {
			copies = append(copies, e.Name())
		}
	}
	if len(copies) != 1 {
		t.Fatalf("该留一支恢复副本，实际 %v", copies)
	}
	raw, err := os.ReadFile(filepath.Join(root, NotesDirName, copies[0]))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "盘上那一版") {
		t.Fatalf("恢复副本里不是盘上那一版：%q", raw)
	}
	// 副本点在开头：它是同一篇的旧版本，不该变成「库里多出来的一篇」。
	after := NewStore(root, "")
	got, err := after.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 {
		t.Fatalf("恢复副本被当成新笔记收进来了：%d 篇", len(got.Notes))
	}
}

// TestMissingFileSurvives 钉文件被人在盘上删掉的那一条：索引保留这一篇、正文空着、
// 报一次缺失，而且不擅自造一个只有标题的文件回去——那会把「我删了它」读成它自己长回来了。
func TestMissingFileSurvives(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "被删的那篇", "还有些字")
	n, _ := lib.NoteByID(one.ID)
	path := filepath.Join(root, filepath.FromSlash(n.External))
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root, "")
	got, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 {
		t.Fatalf("缺文件不能自动删索引：%d 篇", len(got.Notes))
	}
	if ev := s.TakeEvents(); len(ev.Missing) != 1 || ev.Missing[0] != one.ID {
		t.Fatalf("要说一句文件缺失：%+v", ev)
	}
	if s.HasFile(one.ID) {
		t.Fatal("HasFile 还说在，UI 就 warn 不出来")
	}
	// 没写新内容之前保存一次别的（钉住这一篇）：不该顺手把文件建回来。
	if _, err := s.Save(SetPinned(got, one.ID, true)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("应用侧没写过新内容，不该擅自造一个只有标题的文件")
	}
	// 人真的重新写了正文，那就该落盘——缺失不是「这一篇废了」。
	if _, err := s.Save(SetBody(s.Snapshot(), one.ID, "重新写的字", testNow)); err != nil {
		t.Fatal(err)
	}
	if !s.HasFile(one.ID) {
		t.Fatal("写了新正文却没落盘")
	}
}

// TestOrphanImportOnce 钉盘上新丢进来的一篇 .md：收一次，且只收一次。ID 由路径与首行
// 算出来，所以另一个 app 同时扫到它也会归并成同一篇。
func TestOrphanImportOnce(t *testing.T) {
	root := t.TempDir()
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root, "")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(root, NotesDirName, "手放的-12345678.md")
	if err := os.WriteFile(orphan, []byte("# 手放的\n\n从文件管理器拷进来的"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 附件夹与孤儿平级：它不是另一篇笔记，也不该被扫成正文。
	if err := os.MkdirAll(filepath.Join(root, NotesDirName, "另一篇-87654321.assets"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := s.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 {
		t.Fatalf("孤儿该被收进来：%#v", got.Notes)
	}
	n := got.Notes[0]
	if n.Title != "手放的" || n.Body != "从文件管理器拷进来的" {
		t.Fatalf("收进来的形状不对：%#v", n)
	}
	// 收进来就顺手把名字洗成库里的规范形（标题 + ID 尾巴）：「路径永远可由标题与 ID
	// 推出」是改名、附件夹、回收站那几条的共同前提，孤儿不该是例外。
	if n.External != ExternalRel(Layout{}, n.Title, n.ID) {
		t.Fatalf("孤儿没收成规范文件名：%q", n.External)
	}
	if _, err := os.Stat(filepath.Join(root, NotesDirName, "手放的-12345678.md")); !os.IsNotExist(err) {
		t.Fatal("旧名字还留在 notes/，下一次扫描会再收一篇")
	}
	if ev := s.TakeEvents(); ev.Imported != 1 {
		t.Fatalf("该报收编一篇：%+v", ev)
	}
	// 另一本笔记（同目录）读一次：不能多出第二份。
	other := NewStore(root, "")
	again, err := other.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Notes) != 1 {
		t.Fatalf("第二本又收了一遍：%d 篇", len(again.Notes))
	}
	if again.Notes[0].ID != n.ID {
		t.Fatalf("同一支文件的 ID 要稳定：%q vs %q", again.Notes[0].ID, n.ID)
	}
	// 没有 H1 的一篇：标题退回文件名去掉后缀那一段。
	if err := os.WriteFile(filepath.Join(root, NotesDirName, "只有正文-aaaaaaa1.md"), []byte("一个字也没标题"), 0o644); err != nil {
		t.Fatal(err)
	}
	got3, err := other.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	var found Note
	for _, one := range got3.Notes {
		if one.Title == "只有正文" {
			found = one
		}
	}
	if found.ID == "" {
		t.Fatalf("没从文件名倒推出标题：%#v", got3.Notes)
	}
	if found.Body != "一个字也没标题" {
		t.Fatalf("整篇都是正文：%q", found.Body)
	}
	if found.External != ExternalRel(Layout{}, "只有正文", found.ID) {
		t.Fatalf("那一篇没收成规范文件名：%q", found.External)
	}
	// 点在开头的恢复副本不是孤儿：一次冲突不该多出一篇笔记（见
	// TestSaveKeepsRecoveryCopyOnBothChanged），这里钉住扫描跳过它的那一条规则本身。
	if err := os.WriteFile(filepath.Join(root, NotesDirName, recoveryPrefix+"旧的-12345678.md"), []byte("# 旧的\n\n上一版"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got4, err := other.Refresh(); err != nil || len(got4.Notes) != len(got3.Notes) {
		t.Fatalf("恢复副本被当孤儿收进来了：%#v (%v)", got4.Notes, err)
	}
}

// TestDeleteMovesToTrash 钉删除：索引摘掉、文件进 .trash/（带时间戳前缀所以同题删两次
// 不撞名），而且下一次读盘不会把它再捡回来。
func TestDeleteMovesToTrash(t *testing.T) {
	root := t.TempDir()
	_, one := saveOne(t, root, "要删的", "正文")
	s := NewStore(root, "")
	got, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	n, _ := got.NoteByID(one.ID)
	assets := filepath.Join(root, filepath.FromSlash(strings.TrimSuffix(n.External, ".md")+AssetsSuffix))
	if err := os.MkdirAll(assets, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "img-11223344.png"), encodePNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(DeleteNotes(got, []string{one.ID})); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n.External))); !os.IsNotExist(err) {
		t.Fatal("删掉的正文文件还留在 notes/")
	}
	if _, err := os.Stat(assets); !os.IsNotExist(err) {
		t.Fatal("附件夹没跟着 .md 一起走，解包与同步都会多一份")
	}
	trash, err := os.ReadDir(filepath.Join(root, TrashDirName))
	if err != nil {
		t.Fatal(err)
	}
	// 图文不分居：回收站里同时有那支 .md 与那个 .assets/（带内容的那一张）。
	if md, dir := trashedNames(trash); md != 1 || dir != 1 {
		t.Fatalf("回收站里该是一支 .md 加一个附件夹：%v", namesOf(trash))
	}
	var found int
	if err := filepath.WalkDir(filepath.Join(root, TrashDirName), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".png") {
			found++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if found != 1 {
		t.Fatalf("附件没一起进回收站：%v", namesOf(trash))
	}
	after := NewStore(root, "")
	again, err := after.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Notes) != 0 {
		t.Fatalf("回收站里的文件被当孤儿收回来了：%#v", again.Notes)
	}
	// 同题再删一次也要进得了回收站：纳秒前缀保证不撞名。用新开的 Store——拿一个没见过
	// 这篇的快照去删，合并会把它当成「别人新建的」留下（那是对的，删除得是见过它的人才算数）。
	saveOne(t, root, "要删的", "另一篇同名的")
	third := NewStore(root, "")
	lib2, err := third.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(lib2.Notes) != 1 {
		t.Fatalf("第二篇没建起来：%#v", lib2.Notes)
	}
	if _, err := third.Save(DeleteNotes(lib2, []string{lib2.Notes[0].ID})); err != nil {
		t.Fatal(err)
	}
	trash, err = os.ReadDir(filepath.Join(root, TrashDirName))
	if err != nil {
		t.Fatal(err)
	}
	if md, _ := trashedNames(trash); md != 2 {
		t.Fatalf("两次删除要留下两支 .md：%v", namesOf(trash))
	}
}

// trashedNames 数回收站顶层的 .md 与附件夹各几个（附件夹里的文件不算）。
func trashedNames(entries []os.DirEntry) (md, assets int) {
	for _, e := range entries {
		switch {
		case e.IsDir() && strings.HasSuffix(e.Name(), AssetsSuffix):
			assets++
		case !e.IsDir() && strings.HasSuffix(e.Name(), ".md"):
			md++
		}
	}
	return md, assets
}

// TestRenameTitleMovesAssets 钉改标题那一步的三件事：.md 重命名、附件夹跟着重命名、
// 正文里的引用换成新目录名——少一件就是「改了个名字，图片全打不开」。
func TestRenameTitleMovesAssets(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	next, one := NewNote(lib, "", testNow)
	next = SetTitle(next, one.ID, "旧题", testNow)
	// 附件夹的名字与 .md 同名同源（标题 + ID 尾巴），而 ID 是随机号——所以正文里那句
	// 引用要等第一次落盘后按真实文件名写回去，不能在测试里硬编一个尾巴。
	saved, err := s.Save(next)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := saved.NoteByID(one.ID)
	realBase := strings.TrimSuffix(filepath.Base(n.External), ".md")
	assetsDir := filepath.Join(root, NotesDirName, realBase+AssetsSuffix)
	if err := os.MkdirAll(assetsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(assetsDir, "img-11223344.png")
	if err := os.WriteFile(img, encodePNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}
	withRef := SetBody(saved, one.ID, "看图 ![a]("+realBase+AssetsSuffix+"/img-11223344.png)", testNow)
	if _, err := s.Save(withRef); err != nil {
		t.Fatal(err)
	}
	renamed := SetTitle(withRef, one.ID, "新题", testNow)
	got, err := s.Save(renamed)
	if err != nil {
		t.Fatal(err)
	}
	moved, _ := got.NoteByID(one.ID)
	if moved.External != ExternalRel(Layout{}, "新题", one.ID) {
		t.Fatalf("文件名没跟着标题走：%q", moved.External)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(moved.External))); err != nil {
		t.Fatalf("新路径上的文件不在：%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n.External))); !os.IsNotExist(err) {
		t.Fatal("旧名字的文件还留在 notes/")
	}
	// 正文里的引用指的是附件目录，而目录名与文件基名同源派生：两边必须一起换。
	newBase := strings.TrimSuffix(filepath.Base(moved.External), ".md")
	if newBase == realBase {
		t.Fatal("文件名没跟着标题走")
	}
	if !strings.Contains(moved.Body, newBase+AssetsSuffix+"/img-11223344.png") {
		t.Fatalf("正文里的引用没跟着目录改名：%q", moved.Body)
	}
	if _, err := os.Stat(filepath.Join(root, NotesDirName, newBase+AssetsSuffix, "img-11223344.png")); err != nil {
		t.Fatalf("附件夹没跟着 .md 走：%v", err)
	}
	if _, err := os.Stat(assetsDir); !os.IsNotExist(err) {
		t.Fatal("旧的附件夹还留在 notes/，解包与同步都会多一份")
	}
	// 索引里留着新的 External：下一次读盘要能在盘上找到它。
	reloaded := NewStore(root, "")
	again, err := reloaded.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	one2, ok := again.NoteByID(one.ID)
	if !ok || one2.External != moved.External || one2.Body != moved.Body {
		t.Fatalf("重命名之后重读不一致：%#v", one2)
	}
}
