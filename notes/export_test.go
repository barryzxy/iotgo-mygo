package notes

import (
	"archive/zip"
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestExportBaseWipesNames 钉的是文件名那一步：保留字与控制字符换成下划线而不是删掉
// （删掉会让 "a/b" 与 "ab" 撞成同一个文件），首尾的空白与句点去掉（Windows 会静悄悄
// 去掉名字尾巴上的点，"x" 与 "x." 在磁盘上是一个），空标题退回占位串，超长按字符截。
func TestExportBaseWipesNames(t *testing.T) {
	cases := []struct{ in, want string }{
		{"服务器", "服务器"},
		{"", UntitledLabel},
		{"   ", UntitledLabel},
		{"...", UntitledLabel},
		{"  笔记  ", "笔记"},
		{"端口清单.", "端口清单"},
		{`a/b\c:d*e?f"g<h>i|j`, "a_b_c_d_e_f_g_h_i_j"},
		{"换\t行与\r回车", "换_行与_回车"},
		{strings.Repeat("b", MaxExportBase+1), strings.Repeat("b", MaxExportBase)},
		// 截断按字符：超长的中文标题另有一条断言在下面。
		{strings.Repeat("记", MaxExportBase+30), strings.Repeat("记", MaxExportBase)},
		// 正好砍在空格或句点上要再 trim 一次，否则尾巴会被文件系统吃掉。
		{strings.Repeat("x", MaxExportBase-1) + " y", strings.Repeat("x", MaxExportBase-1)},
	}
	for _, one := range cases {
		if got := exportBase(one.in); got != one.want {
			t.Errorf("exportBase(%q) = %q，想要 %q", one.in, got, one.want)
		}
	}
	// 按字节截会把中文标题末尾那个字砍成半个，补出来的替换符会跟着进文件名。
	if cut := exportBase(strings.Repeat("记", MaxExportBase+30)); len([]rune(cut)) != MaxExportBase || strings.Contains(cut, "\ufffd") {
		t.Fatalf("中文标题截完既不能超长也不能带半个字：%q", cut)
	}
}

// TestExportUniqueSuffixesOnClash 钉重名补号：撞了补 " (2)"、再补 " (3)"，而比对按小写
// ——大小写不分的文件系统上 "Note.md" 与 "note.md" 是同一个文件。
func TestExportUniqueSuffixesOnClash(t *testing.T) {
	taken := map[string]bool{}
	if got := exportUnique("Note", taken); got != "Note" {
		t.Fatalf("没撞名时不加后缀：%q", got)
	}
	if got := exportUnique("note", taken); got != "note (2)" {
		t.Fatalf("小写撞了也要补号：%q", got)
	}
	if got := exportUnique("NOTE", taken); got != "NOTE (3)" {
		t.Fatalf("第三份该补到 (3)：%q", got)
	}
	if got := exportUnique("别的", taken); got != "别的" {
		t.Fatalf("没撞的不该跟着加号：%q", got)
	}
}

// TestNoteMarkdownCarriesTitle 钉的是导出的字节：标题在最前面补一行 H1，正文已经有
// 同一句时不补（补了就是两行一样的题，而读回来会多出库里没有的一行）；占位串不当标题；
// 结尾不补换行——写出去的就是这一个串，以后 baseline 比的也是它。
func TestNoteMarkdownCarriesTitle(t *testing.T) {
	cases := []struct{ title, body, want string }{
		{"服务器", "# 端口\n清单", "# 服务器\n\n# 端口\n清单"},
		{"服务器", "正文", "# 服务器\n\n正文"},
		{"服务器", "# 服务器\n正文", "# 服务器\n正文"},
		{"服务器", "  # 服务器  \n正文", "  # 服务器  \n正文"},
		{"服务器", "#服务器\n正文", "# 服务器\n\n#服务器\n正文"},   // 没空格的不是 H1，题还得补
		{"服务器", "## 二级\n正文", "# 服务器\n\n## 二级\n正文"}, // 第二级不算题
		{"服务器", "\n\n# 服务器\n正文", "\n\n# 服务器\n正文"},  // 第一个非空行才是题
		{"", "正文", "正文"},
		{UntitledLabel, "正文", "正文"},
		{"   ", "正文", "正文"},
		{"服务器", "", "# 服务器"},
		{"服务器", "   ", "# 服务器"},
	}
	for _, one := range cases {
		if got := NoteMarkdown(one.title, one.body); got != one.want {
			t.Errorf("NoteMarkdown(%q, %q) = %q，想要 %q", one.title, one.body, got, one.want)
		}
	}
}

// TestLibraryFilesPaths 钉整本摊出来的层级与顺序：文件夹路径进 zip 条目、同层里
// 钉住的在前、没展开的那一支也要一起导（导出没有「折叠着就不导」这一说）。
func TestLibraryFilesPaths(t *testing.T) {
	got := []string{}
	for _, one := range LibraryFiles("", treeFixture()) {
		got = append(got, one.Path)
	}
	want := []string{
		"机房/A 排/A 排里的.md",
		"机房/钉住的.md",
		"机房/没钉的.md",
		"收起来/看不见的.md",
		"根上的.md",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("路径或顺序不对：\n got %v\nwant %v", got, want)
	}
}

// TestLibraryFilesDedupsPerFolder 钉两件事：同一目录里同题的篇要补号而不是互相盖掉，
// 而不同路径上的同题不该被拉到一个名单里。去重按「整条路径」算，所以两个平级的同名
// 文件夹（磁盘上本来就共存不了）会合并成一层并一起参与补号——那正是该补号的情形。
func TestLibraryFilesDedupsPerFolder(t *testing.T) {
	lib := Library{
		Version: Version,
		Folders: []Folder{
			{ID: "a", Name: "机房", Parent: "", Order: 0},
			{ID: "x", Name: "服务器", Parent: "", Order: 1},
			{ID: "b", Name: "机房", Parent: "x", Order: 0},
		},
		Notes: []Note{
			{ID: "1", Title: "清单", Folder: "a", Order: 0},
			{ID: "2", Title: "清单", Folder: "a", Order: 1},
			{ID: "3", Title: "清单", Folder: "b", Order: 0},
		},
	}
	var got []string
	for _, one := range LibraryFiles("", lib) {
		got = append(got, one.Path)
	}
	want := []string{"机房/清单.md", "机房/清单 (2).md", "服务器/机房/清单.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("去重该按目录各自算：\n got %v\nwant %v", got, want)
	}
	// 第三条没被顶成 "清单 (3).md"：它在自己的目录里是第一次出现。
	if got[2] != "服务器/机房/清单.md" {
		t.Fatal("不同目录的同名篇被拉到一个名单里了")
	}
}

// TestLibraryFilesKeepsUnreachableNotes 钉的是坏库那一条：父链成环时树里走不到环里的
// 那一篇，可它仍在库里——少导一篇是「导了 20 篇只剩 18 个」，比层级丢了严重。
func TestLibraryFilesKeepsUnreachableNotes(t *testing.T) {
	lib := Library{
		Version: Version,
		Folders: []Folder{{ID: "a", Name: "A", Parent: "b"}, {ID: "b", Name: "B", Parent: "a"}},
		Notes:   []Note{{ID: "n", Title: "环里的", Folder: "a", Order: 0}, {ID: "r", Title: "根上的", Order: 0}},
	}
	if err := Validate(lib); err == nil {
		t.Fatal("这份 fixture 本该不合法，否则测不到那一条")
	}
	var got []string
	for _, one := range LibraryFiles("", lib) {
		got = append(got, one.Path)
	}
	want := []string{"根上的.md", "环里的.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("走不到的那一篇该补在末尾而不是没了：%v", got)
	}
}

// TestLibraryZipRoundTrip 钉压出去再读回来的那两层：条目名与内容都得一字不差，
// 而 Body 是 NoteMarkdown 那份（带补出来的 H1）而不是库里正文的裸串。
func TestLibraryZipRoundTrip(t *testing.T) {
	lib := Library{
		Version: Version,
		Folders: []Folder{{ID: "a", Name: "机房", Parent: "", Order: 0}},
		Notes: []Note{
			{ID: "1", Title: "清单", Folder: "a", Body: "- 10.0.0.8", Order: 0},
		},
	}
	raw, err := LibraryZip("", lib)
	if err != nil {
		t.Fatalf("压一份失败：%v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("读回来失败：%v", err)
	}
	if len(zr.File) != 1 {
		t.Fatalf("条目数不对：%d", len(zr.File))
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatalf("开条目失败：%v", err)
	}
	defer rc.Close()
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("读条目失败：%v", err)
	}
	if zr.File[0].Name != "机房/清单.md" {
		t.Errorf("条目名不对：%q", zr.File[0].Name)
	}
	if want := "# 清单\n\n- 10.0.0.8"; string(body) != want {
		t.Errorf("条目内容不对：\n got %q\nwant %q", body, want)
	}
}

// TestWithDraftsExportsTheScreen 钉的是「导出读屏幕上那一本」：草稿里没落盘的正文与
// 标题要跟着出去（库写不进去时人更要能拿走自己写的字），而标题清空了要用占位串——
// 树里那一行显示的正是它，flush 写进库的也正是它。
func TestWithDraftsExportsTheScreen(t *testing.T) {
	lib, n := NewNote(Library{Version: Version}, "", time.Now())
	lib = SetTitle(lib, n.ID, "旧的", time.Now())
	lib = SetBody(lib, n.ID, "旧正文", time.Now())

	got := WithDrafts(lib, func(id string) (string, string, bool) {
		if id != n.ID {
			return "", "", false
		}
		return "新题", "新正文", true
	})
	one, ok := got.NoteByID(n.ID)
	if !ok {
		t.Fatal("篇没了")
	}
	if one.Title != "新题" || one.Body != "新正文" {
		t.Fatalf("草稿的现值没顶上去：%#v", one)
	}
	if lib.Notes[0].Title != "旧的" {
		t.Fatal("WithDrafts 不该改原来的那一份")
	}

	// 标题清空了：占位串而不是空串，这样文件名、以及要不要补 H1 都与屏幕上看见的一致。
	cleared := WithDrafts(lib, func(id string) (string, string, bool) {
		return "", "只剩正文", true
	})
	if got := NoteMarkdown(cleared.Notes[0].Title, cleared.Notes[0].Body); got != "只剩正文" {
		t.Fatalf("清空标题的一篇该导出裸正文（与库里没标题那一篇一样）：%q", got)
	}
	if exportBase(cleared.Notes[0].Title) != UntitledLabel {
		t.Fatalf("文件名该是占位串：%q", cleared.Notes[0].Title)
	}

	// 没有草稿的那一篇原样留着；drafts 为 nil 时整本不动。
	none := WithDrafts(lib, nil)
	if none.Notes[0].Title != "旧的" {
		t.Fatal("没有草稿来源时不该改任何东西")
	}
}
