package notes

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testNow 是测试里所有时间戳的来源：库里的 Created/Updated 参与排序，拿墙上时钟
// 会让某一天的用例因为跨了秒而换一个顺序。
var testNow = time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)

// TestSaveKeepsWhatAnotherWindowWrote 是这次改动真正要钉的那件事：两个窗口共用同一本
// 目录里的那一份索引，谁后写谁不能把对方刚写的那一篇抹掉。
func TestSaveKeepsWhatAnotherWindowWrote(t *testing.T) {
	root := t.TempDir()
	a := NewStore(root, "")
	libA, err := a.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	// B 在 A 写之前就拿到了快照——这正是「两个窗口都开着笔记页」的现场。
	b := NewStore(root, "")
	libB, err := b.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}

	withOne, one := NewNote(libA, "", testNow)
	if _, err := a.Save(withOne); err != nil {
		t.Fatal(err)
	}
	withTwo, two := NewNote(libB, "", testNow)
	saved, err := b.Save(withTwo)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := saved.NoteByID(one.ID); !ok {
		t.Fatalf("A 写的那一篇被 B 的整块覆盖抹掉了：%#v", saved.Notes)
	}
	if _, ok := saved.NoteByID(two.ID); !ok {
		t.Fatalf("B 自己写的那一篇反倒没了：%#v", saved.Notes)
	}

	// A 手里还是那份旧基准，它再写一篇：B 那一篇照样不能没。
	withThree, three := NewNote(saved, "", testNow)
	got, err := a.Save(withThree)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 3 {
		t.Fatalf("三篇该都在：%d 篇", len(got.Notes))
	}
	if _, ok := got.NoteByID(three.ID); !ok {
		t.Fatal("A 第二次写的那一篇没落库")
	}
	// 三篇都得有正文文件：库里有一句而盘上没有，等于「索引说有、人打开没有」。
	for _, id := range []string{one.ID, two.ID, three.ID} {
		if !a.HasFile(id) {
			t.Errorf("%s 没有落成正文文件", id)
		}
	}
}

// TestSaveKeepsAnotherWindowEdits 说的是同一件事的另一头：我们没动过的那一篇，要用
// 库里那一份，而不是拿自己快照里的旧正文盖回去。
func TestSaveKeepsAnotherWindowEdits(t *testing.T) {
	root := t.TempDir()
	a := NewStore(root, "")
	lib, err := a.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	withSeed, seed := NewNote(lib, "", testNow)
	if _, err := a.Save(withSeed); err != nil {
		t.Fatal(err)
	}
	b := NewStore(root, "")
	stale, err := b.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	// B 把 seed 改了并落盘。
	bSaved := SetBody(stale, seed.ID, "另一个窗口写的正文", testNow)
	if _, err := b.Save(bSaved); err != nil {
		t.Fatal(err)
	}
	// A 拿着旧快照，只新加一篇：seed 必须是 B 写过的那一版。
	withNew, _ := NewNote(a.Snapshot(), "", testNow)
	got, err := a.Save(withNew)
	if err != nil {
		t.Fatal(err)
	}
	kept, ok := got.NoteByID(seed.ID)
	if !ok {
		t.Fatal("seed 没了")
	}
	if kept.Body != "另一个窗口写的正文" {
		t.Fatalf("A 把 B 的正文盖回去了：%q", kept.Body)
	}
}

// TestSaveDropsWhatWeDeleted 钉住删除这一侧：我们删掉的那一篇，别人库里还有也不能
// 把它捞回来——否则「删了又冒出来」会变成永远删不掉的一篇。
func TestSaveDropsWhatWeDeleted(t *testing.T) {
	root := t.TempDir()
	lib, _ := NewNote(Library{}, "", testNow)
	lib, other := NewNote(lib, "", testNow)
	first := NewStore(root, "")
	if _, err := first.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Save(lib); err != nil {
		t.Fatal(err)
	}
	second := NewStore(root, "")
	base, err := second.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	// 第二个窗口改的是 other，我们这边删的是 lib 里那第一篇。
	changed := SetBody(base, other.ID, "别人写的", testNow)
	if _, err := second.Save(changed); err != nil {
		t.Fatal(err)
	}
	dropped := lib.Notes[0].ID
	deleted := DeleteNotes(lib, []string{dropped})
	got, err := first.Save(deleted)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 {
		t.Fatalf("删掉的那一篇被合并捞回来了：%#v", got.Notes)
	}
	if got.Notes[0].Body != "别人写的" {
		t.Fatalf("别人改的正文没保住：%q", got.Notes[0].Body)
	}
	if n, ok := got.NoteByID(dropped); ok && n.External != "" {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(n.External))); err == nil {
			t.Fatal("删掉的正文文件没进回收站，孤儿扫描会把它再收一篇")
		}
	}
}

// TestSaveRejectsOversizeNote 说的是正文上限那一挡：超了的这篇写不出去，而且库里原有
// 那一版一个字都不动——半新半旧的库比一次失败的保存难收拾得多。
func TestSaveRejectsOversizeNote(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root, "")
	lib, err := s.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	withSeed, seed := NewNote(lib, "", testNow)
	if _, err := s.Save(withSeed); err != nil {
		t.Fatal(err)
	}
	big := withSeed.Clone()
	big.Notes = append(big.Notes, Note{
		ID:       NewID(),
		Revision: NewID(),
		Body:     strings.Repeat("x", MaxNotePayload+1),
	})
	if _, err := s.Save(big); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("超上限要回 ErrTooLarge，实际：%v", err)
	}
	after := NewStore(root, "")
	got, err := after.Load(Migration{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Notes) != 1 || got.Notes[0].ID != seed.ID {
		t.Fatalf("库里那一版被动过了：%#v", got.Notes)
	}
}

// TestMigrationsRunOnce 钉两条一次性迁移：跑第二遍不能多出第二份，而闸门现在是索引里
// 的那个 version——旧的 KV 键由 internal/app 负责，这个包只管把字接成篇。
func TestMigrationsRunOnce(t *testing.T) {
	root := t.TempDir()
	m := Migration{
		App:         "modbus",
		GlobalTitle: "General Notes",
		GlobalBody:  "# 老的那本",
		Profiles: []LegacyProfileNote{
			{Host: HostRef{ID: "aabb", Address: "10.0.0.8", User: "root", Label: "web01"}, Body: "上去先看 nginx"},
			{Host: HostRef{ID: "ccdd", Label: "空的那台"}, Body: ""},
		},
	}
	first := NewStore(root, "")
	lib, err := first.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Notes) != 2 {
		t.Fatalf("该迁出两篇（空正文那篇不算）：%#v", lib.Notes)
	}
	if lib.Version != Version {
		t.Fatalf("迁移完要把版本钉上：%d", lib.Version)
	}
	var hostTag, appTag string
	for _, n := range lib.Notes {
		for _, tag := range n.Tags {
			if _, ok := ParseHostTag(tag); ok {
				hostTag = tag
			}
			if name, ok := ParseAppTag(tag); ok {
				appTag = name
			}
		}
	}
	if h, ok := ParseHostTag(hostTag); !ok || h.ID != "aabb" {
		t.Fatalf("配置档那篇要挂上 host 串，读不回：%q", hostTag)
	}
	if appTag != "modbus" {
		t.Fatalf("迁出来的篇要认得出是哪个 app 写的：%q", appTag)
	}

	second := NewStore(root, "")
	again, err := second.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Notes) != 2 {
		t.Fatalf("跑第二遍多出东西了：%d 篇", len(again.Notes))
	}
}

// TestValidateGraph 是一个库能不能落盘的那几条：指向不存在的文件夹、父链成环、以及
// 只算正文不算包装的上限。环只有别人写坏数据或旧迁移留下这一种来路，而它一来就是
// 界面画不出来，所以必须在这里挡。
func TestValidateGraph(t *testing.T) {
	if err := Validate(Library{Version: Version}); err != nil {
		t.Fatal(err)
	}
	missing := Library{Version: Version, Notes: []Note{{ID: "n", Folder: "gone"}}}
	if err := Validate(missing); err == nil {
		t.Fatal("笔记指着不存在的文件夹要报错")
	}
	cycle := Library{Version: Version, Folders: []Folder{{ID: "a", Parent: "b"}, {ID: "b", Parent: "a"}}}
	if err := Validate(cycle); err == nil {
		t.Fatal("父链成环要报错")
	}
	self := Library{Version: Version, Folders: []Folder{{ID: "a", Parent: "a"}}}
	if err := Validate(self); err == nil {
		t.Fatal("自己当自己的父也要认出来")
	}
}

// TestValidateRejectsEscapingExternal 钉索引里那一条路径：库是几本 app 共用的目录，
// 而 library.json 是人能打开手改的——一个 "../app.db" 就能让「删一篇」变成「删邻居」。
func TestValidateRejectsEscapingExternal(t *testing.T) {
	for _, rel := range []string{"../secret.md", "notes/../notes/a.md", "notes/", "app.db", "/tmp/a.md", `notes\a.md`} {
		lib := Library{Version: Version, Notes: []Note{{ID: "n", External: rel}}}
		if err := Validate(lib); err == nil {
			t.Errorf("External=%q 要挡下来", rel)
		}
	}
	if err := Validate(Library{Version: Version, Notes: []Note{{ID: "n", External: "notes/a-12345678.md"}}}); err != nil {
		t.Errorf("规矩的路径不该报错：%v", err)
	}
}
