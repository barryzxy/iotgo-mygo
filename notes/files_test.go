package notes

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// encodePNG 造一张真图当测试素材：SniffImage 认的是魔数，随手拼的字节头是骗不过它的
// ——那正是「人从微信另存为能造出叫 .jpg 的 webp」这一条要防的现场。
func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: byte(x % 256), G: byte(y % 256), B: 0xff, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestNoteFileNameIsStable 钉文件名的形状：标题洗过 + ID 前 8 位。带上后缀是为了两件事
// ——同题的两篇不撞车，以及改标题只是重命名而不是「先扫一遍目录看有没有重名」。
func TestNoteFileNameIsStable(t *testing.T) {
	name := NoteFileName("端口/清单", "aabbccddeeff0011")
	if name != "端口_清单-aabbccdd.md" {
		t.Fatalf("文件名不对：%q", name)
	}
	if got := ExternalRel(Layout{}, "端口/清单", "aabbccddeeff0011"); got != "notes/"+name {
		t.Fatalf("索引里存的相对路径不对：%q", got)
	}
	// ID 不是十六进制也得给出一条定长合规的尾巴：同题的两篇不撞车只算一半，另一半是
	// titleFromName 还能把它砍回标题（没有 H1 的那一篇只剩这一条凭据）。
	odd := NoteFileName("同一句题", "zz")
	if !isHexish(strings.TrimSuffix(strings.TrimPrefix(odd, "同一句题-"), ".md")) || !strings.HasPrefix(odd, "同一句题-") {
		t.Errorf("非十六进制的 ID 该退回哈希尾巴：%q", odd)
	}
	if got := titleFromName(odd); got != "同一句题" {
		t.Errorf("尾巴砍不回标题：%q → %q", odd, got)
	}
	// 旧附件夹与 .md 只差一个后缀：改名那一步靠这一点把两边一起挪走。
	if got := assetsBase(name); got != "端口_清单-aabbccdd"+AssetsSuffix {
		t.Errorf("附件夹基名与 .md 不同源：%q", got)
	}
	if got := AssetsDirRel(Layout{}, "端口/清单", "aabbccddeeff0011"); got != NotesDirName+"/端口_清单-aabbccdd"+AssetsSuffix {
		t.Errorf("附件夹路径不对：%q", got)
	}
}

// TestStripFirstH1RoundTrip 钉写出去与读回来互为逆运算：只要标题与正文不成对到
// 「正文自己以同一句 H1 开头」那一步，补出来的那一行剥回去必须字节不变。这条一旦飘开，
// 每次外部编辑都会让正文多出一行或少一行。
func TestStripFirstH1RoundTrip(t *testing.T) {
	cases := []struct{ title, body string }{
		{"服务器", "正文"},
		{"服务器", "# 端口\n清单"},   // 正文自己的 H1 是另一句话，不是这篇的题
		{"服务器", "\n\n正文"},     // 补题时插的分隔只能吃掉一个
		{"服务器", ""},           // 空正文只剩标题那一行
		{"带 空格 的题", "  正文"},   // 标题里的空白不参与定位
		{"T", "# 别的\n再一行"},    // 正文第一个非空行是另一句 H1
		{"题", "正文\n\n\n结尾空行"}, // 尾巴上的空行是人的排版
	}
	for _, one := range cases {
		content := NoteMarkdown(one.title, one.body)
		title, body := stripFirstH1(content)
		if title != one.title || body != one.body {
			t.Errorf("%q 绕一圈变成了 (%q, %q)", one.title+" / "+one.body, title, body)
		}
		if again := NoteMarkdown(title, body); again != content {
			t.Errorf("%q 重写的字节与原来不同：\n got %q\nwant %q", one.title, again, content)
		}
	}
	// 没有 H1 的一篇：标题由调用方给兜底（索引里那一句），正文整篇不动。
	title, body := stripFirstH1("只有正文")
	if title != "" || body != "只有正文" {
		t.Fatalf("没有 H1 时不该编出标题：(%q, %q)", title, body)
	}
	got, rest := parseNoteFile("只有正文", "索引里的题")
	if got != "索引里的题" || rest != "只有正文" {
		t.Fatalf("兜底标题或正文不对：(%q, %q)", got, rest)
	}
}

// TestTitleFromName 钉文件名倒推标题：只有尾巴确实是 8 位十六进制时才砍。标题里带
// 横杠是常事，砍错一位就把 "2024-清单" 变成了 "2024"。
func TestTitleFromName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"端口清单-aabbccdd.md", "端口清单"},
		{"2024-清单-aabbccdd.md", "2024-清单"},
		{"没有后缀.md", "没有后缀"},
		{"尾巴不是十六进制-deadggff.md", "尾巴不是十六进制-deadggff"},
		{"尾巴短了-abc.md", "尾巴短了-abc"},
		{".md", ""},
	}
	for _, one := range cases {
		if got := titleFromName(one.in); got != one.want {
			t.Errorf("titleFromName(%q) = %q，想要 %q", one.in, got, one.want)
		}
	}
}

// TestCheckExternalPath 钉那条「不许走出库根」。这一段与 Validate 里那一条是同一件事，
// 单独立一个用例是因为它挡的是磁盘动作（读、改名、进回收站），出错就是删邻居。
func TestCheckExternalPath(t *testing.T) {
	ok := []string{"", "notes/a.md", "notes/a-12345678.md", "notes/sub/a.md", "notes/a-12345678_assets/img.png"}
	for _, rel := range ok {
		if err := checkExternalPath(rel); err != nil {
			t.Errorf("checkExternalPath(%q) 报错了：%v", rel, err)
		}
	}
	bad := []string{"a.md", "../notes/a.md", "notes/../secret.md", "notes/", "notes//a.md", "notes/./a.md", "/notes/a.md", `notes\a.md`}
	for _, rel := range bad {
		if err := checkExternalPath(rel); err == nil {
			t.Errorf("checkExternalPath(%q) 该报错", rel)
		}
	}
}

// TestWriteFileAtomicLeavesNoTemp 钉原子替换不留临时文件：半篇 .md 比一次失败的保存难
// 解释，而留在 notes/ 里的临时文件会被孤儿扫描当成一篇新笔记。
func TestWriteFileAtomicLeavesNoTemp(t *testing.T) {
	root := t.TempDir()
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	rel := ExternalRel(Layout{}, "清单", "aabbccddeeff")
	for _, text := range []string{"第一版", "第二版"} {
		if err := writeFileAtomic(root, rel, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := readNoteFile(root, rel)
	if err != nil {
		t.Fatal(err)
	}
	if got != "第二版" {
		t.Fatalf("替换没生效：%q", got)
	}
	entries, err := os.ReadDir(filepath.Join(root, NotesDirName))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("notes/ 里多出了东西（临时文件没扫干净）：%v", entries)
	}
}

// TestSniffImage 钉认格式靠魔数：png/jpeg/gif 都该认得，伪装的与不收的该报 ErrBadImage，
// 尺寸越界的该报 ErrImageSize——两者在 UI 是两句话，不能混成一句「图不行」。
func TestSniffImage(t *testing.T) {
	var jpegBuf, gifBuf bytes.Buffer
	if err := jpeg.Encode(&jpegBuf, image.NewRGBA(image.Rect(0, 0, 40, 30)), &jpeg.Options{Quality: 60}); err != nil {
		t.Fatal(err)
	}
	// gif 只收调色板图：palette 为空时连 Encode 自己都过不去，那不是要测的形状。
	gifImg := image.NewPaletted(image.Rect(0, 0, 40, 30), color.Palette{color.Black, color.White})
	if err := gif.Encode(&gifBuf, gifImg, nil); err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		data []byte
		want string
	}{
		{encodePNG(t, 40, 30), "png"},
		{jpegBuf.Bytes(), "jpg"},
		{gifBuf.Bytes(), "gif"},
	} {
		ext, err := SniffImage(one.data)
		if err != nil || ext != one.want {
			t.Errorf("认格式：%q, %v（想要 %q）", ext, err, one.want)
		}
	}
	if _, err := SniffImage([]byte("这不是图")); !errors.Is(err, ErrBadImage) {
		t.Errorf("不收的字节要回 ErrBadImage：%v", err)
	}
	if _, err := SniffImage(encodePNG(t, 4, 4)); !errors.Is(err, ErrImageSize) {
		t.Errorf("垃圾尺寸要回 ErrImageSize：%v", err)
	}
	// 一张写着超大尺寸的 PNG 头：DecodeConfig 只读头部，所以不必真造一张 16001px 的图。
	// IHDR 的 CRC 要跟着重算：png 解码器验它，不重算就只能测到「头都不对」那一条。
	huge := encodePNG(t, 20, 20)
	idx := bytes.Index(huge, []byte("IHDR"))
	if idx < 0 || len(huge) < idx+21 {
		t.Fatal("这份 PNG 素材不对，测不了尺寸那一挡")
	}
	binary.BigEndian.PutUint32(huge[idx+4:idx+8], maxImageSide+1) // IHDR data 的前四字节是宽度
	binary.BigEndian.PutUint32(huge[idx+17:idx+21], crc32.ChecksumIEEE(huge[idx:idx+17]))
	if _, err := SniffImage(huge); !errors.Is(err, ErrImageSize) {
		t.Errorf("超长边也要回 ErrImageSize：%v", err)
	}
}

// TestSaveImageContentAddressed 钉附件那一路：落盘名带内容哈希，同一张图插两遍只落
// 一份，而正文里引用的相对路径与那一份文件同名——拷贝整本时引用关系不破。
func TestSaveImageContentAddressed(t *testing.T) {
	root := t.TempDir()
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	data := encodePNG(t, 40, 30)
	ref, err := SaveImage(root, Library{}, "", "端口清单", "aabbccddeeff", data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ref, "![](端口清单-aabbccdd"+AssetsSuffix+"/img-") || !strings.HasSuffix(ref, ".png)") {
		t.Fatalf("引用串不对：%q", ref)
	}
	again, err := SaveImage(root, Library{}, "", "端口清单", "aabbccddeeff", data)
	if err != nil || again != ref {
		t.Fatalf("同一张图第二次该给出同一个引用：%q vs %q (%v)", again, ref, err)
	}
	// 引用是相对 notes/ 的那一层写的，落盘路径按库根算：两边必须指到同一个文件。
	dir, name := filepath.Split(filepath.Join(root, NotesDirName, filepath.FromSlash(strings.TrimSuffix(strings.TrimPrefix(ref, "![]("), ")"))))
	if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
		t.Fatalf("引用指的附件不存在：%v", err)
	}
	if _, err := SaveImage(root, Library{}, "", "端口清单", "aabbccddeeff", []byte("不是图")); !errors.Is(err, ErrBadImage) {
		t.Fatalf("不收的字节别落盘：%v", err)
	}
	if _, err := SaveImage(root, Library{}, "", "端口清单", "aabbccddeeff", make([]byte, MaxImageBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("超上限要回独立错误（与正文上限共用 ErrTooLarge，UI 一人一句）：%v", err)
	}
	if _, err := SaveImage("", Library{}, "", "题", "id", data); !errors.Is(err, ErrNoRoot) {
		t.Fatalf("没有库根时要回 ErrNoRoot：%v", err)
	}
}

// TestRewriteAssetRefs 钉改名时附件目录前缀跟着换（*_assets 与旧 *.assets）。
func TestRewriteAssetRefs(t *testing.T) {
	body := "看图：![a](端口清单-aabbccdd" + AssetsSuffix + "/img-11223344.png)\n再来一张 ![b](别的-11223344" + AssetsSuffix + "/img-99887766.png)"
	got := rewriteAssetRefs(body, "notes/端口清单-aabbccdd.md", "notes/机房清单-aabbccdd.md")
	want := "看图：![a](机房清单-aabbccdd" + AssetsSuffix + "/img-11223344.png)\n再来一张 ![b](别的-11223344" + AssetsSuffix + "/img-99887766.png)"
	if got != want {
		t.Fatalf("只该换这一篇自己的目录：\n got %q\nwant %q", got, want)
	}
	if same := rewriteAssetRefs(want, "notes/机房清单-aabbccdd.md", "notes/机房清单-aabbccdd.md"); same != want {
		t.Fatalf("同名时不该动：%q", same)
	}
	legacy := "看图：![a](端口清单-aabbccdd" + LegacyAssetsSuffix + "/img-1.png)"
	gotLegacy := rewriteAssetRefs(legacy, "notes/端口清单-aabbccdd.md", "notes/机房清单-aabbccdd.md")
	wantLegacy := "看图：![a](机房清单-aabbccdd" + LegacyAssetsSuffix + "/img-1.png)"
	if gotLegacy != wantLegacy {
		t.Fatalf("旧 *.assets 也该跟着换：\n got %q\nwant %q", gotLegacy, wantLegacy)
	}
	shared := "看图：![a](assets/img-11223344.png)"
	if got := rewriteAssetRefs(shared, "notes/a.md", "notes/b.md"); got != shared {
		t.Fatalf("共享 assets/ 引用不该被改写：%q", got)
	}
}

// TestSharedAssetRefs 钉正文里共享 assets/ 链接目标的抽取：只认括号里的，去重保序。
func TestSharedAssetRefs(t *testing.T) {
	body := "口说 assets/skip.png\n![a](assets/img-1.png) 再 ![b](assets/img-1.png) 与 ![c](assets/img-2.jpg)"
	got := sharedAssetRefs(body)
	want := []string{"assets/img-1.png", "assets/img-2.jpg"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("sharedAssetRefs = %v, want %v", got, want)
	}
}

// forceReadOnly 把一支文件标成只读，并在用例结束时改回来——不改回来 t.TempDir 删不动
// （Windows 上只读文件删不掉），那句清理失败会让人以为是功能坏了。拦不住写的环境（跑
// 在 root 下、或文件系统不认权限位）直接跳过：那种现场报红只会教人忽略真信号。
func forceReadOnly(t *testing.T, abs string) {
	t.Helper()
	if err := os.Chmod(abs, 0o444); err != nil {
		t.Skipf("这个环境改不了权限：%v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(abs, 0o600) })
	info, err := os.Stat(abs)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o200 != 0 {
		t.Skip("这个环境不认只读位，测不出被拦下那一步")
	}
}

// TestPruneTrashOnlyAgesOut 钉保留期：过期的删、没到期的留着、名字里没有我们那个纳秒
// 前缀的退回修改时间。回收站是「删了还能拿回来」唯一的那条路，提前清掉等于删人的稿；
// 而永远清不掉的那一种会变成第二个正文目录。
func TestPruneTrashOnlyAgesOut(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	dir := filepath.Join(root, TrashDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	stale := time.Now().Add(-41 * 24 * time.Hour).UnixNano()
	fresh := now.Add(-2 * 24 * time.Hour).UnixNano()
	write := func(name string) string {
		abs := filepath.Join(dir, name)
		if err := os.WriteFile(abs, []byte("旧内容"), 0o600); err != nil {
			t.Fatal(err)
		}
		return abs
	}
	oldStamped := write(strconv.FormatInt(stale, 10) + "-老笔记.md")
	freshStamped := write(strconv.FormatInt(fresh, 10) + "-新笔记.md")
	oldPlain := write("手拖进来的.md")
	if err := os.Chtimes(oldPlain, now.Add(-90*24*time.Hour), now.Add(-90*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	freshPlain := write("刚拖进来的.md")
	// 附件夹是一整个目录，跟着 .md 一起进回收站（名字多一个后缀），同样要能被清掉。
	oldAssets := filepath.Join(dir, strconv.FormatInt(stale, 10)+"-老笔记.assets")
	if err := os.MkdirAll(filepath.Join(oldAssets, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldAssets, "sub", "img-1.png"), []byte("图"), 0o600); err != nil {
		t.Fatal(err)
	}

	removed, err := PruneTrash(root, now)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 3 {
		t.Fatalf("清掉了 %d 条，想要两支 .md 与一个附件夹", removed)
	}
	for _, gone := range []string{oldStamped, oldPlain, oldAssets} {
		if _, err := os.Stat(gone); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("过保留期的还留着：%s（%v）", filepath.Base(gone), err)
		}
	}
	for _, kept := range []string{freshStamped, freshPlain} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("没到期的不该动：%v", err)
		}
	}
	// 没有回收站目录（从没删过一篇）不是错误：启动时那一句「清过几条」不该因此报错。
	if n, err := PruneTrash(t.TempDir(), now); err != nil || n != 0 {
		t.Errorf("空库根上 PruneTrash = (%d, %v)，想要 (0, nil)", n, err)
	}
	if n, err := PruneTrash("", now); err != nil || n != 0 {
		t.Errorf("没有库根时 PruneTrash = (%d, %v)，想要 (0, nil)", n, err)
	}
}

// TestReadOnlyNoteIsNotWritten 钉只读保护：磁盘上那一版必须原样留着，而索引里的
// Baseline 不能跟着刷——刷了下一轮就不再试着写，而人以为已经存上了（其实一个字都没
// 进去）。同时 Save 本身不失败：一个只读的一篇不该让整本库写不进去。
func TestReadOnlyNoteIsNotWritten(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "端口清单", "10.0.0.8 用 502")
	n, _ := lib.NoteByID(one.ID)
	abs := filepath.Join(root, filepath.FromSlash(n.External))
	forceReadOnly(t, abs)
	onDisk, err := os.ReadFile(abs)
	if err != nil {
		t.Fatal(err)
	}

	s := NewStore(root, "")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	s.TakeEvents()
	saved, err := s.Save(SetBody(lib, one.ID, "改成 5020", testNow))
	if err != nil {
		t.Fatalf("只读的一篇不该让保存整体失败：%v", err)
	}
	got, _ := saved.NoteByID(one.ID)
	if got.Baseline != Hash(string(onDisk)) {
		t.Errorf("Baseline 被刷成了 %q，想让它停在盘上那一版（否则下一轮不再报只读）", got.Baseline)
	}
	ev := s.TakeEvents()
	if len(ev.ReadOnly) != 1 || ev.ReadOnly[0] != n.External {
		t.Errorf("Events.ReadOnly = %v，想要 [%q]", ev.ReadOnly, n.External)
	}
	again, err := os.ReadFile(abs)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(onDisk) {
		t.Errorf("磁盘上那一版被改了：\n got %q\nwant %q", again, onDisk)
	}
}

// TestReadOnlyNoteKeepsPathOnRename 钉改名对只读的一篇也不做：索引改了名而文件还叫旧
// 名，下一轮读盘会把标题倒推回旧的那一句——两边说的不是同一件事比改不动更糟。
func TestReadOnlyNoteKeepsPathOnRename(t *testing.T) {
	root := t.TempDir()
	lib, one := saveOne(t, root, "端口清单", "清单")
	n, _ := lib.NoteByID(one.ID)
	abs := filepath.Join(root, filepath.FromSlash(n.External))
	forceReadOnly(t, abs)

	s := NewStore(root, "")
	if _, err := s.Load(Migration{}); err != nil {
		t.Fatal(err)
	}
	s.TakeEvents()
	saved, err := s.Save(SetTitle(lib, one.ID, "机房清单", testNow))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := saved.NoteByID(one.ID)
	if got.External != n.External {
		t.Errorf("索引里的路径改成了 %q，盘上的文件还叫 %q", got.External, n.External)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Errorf("旧文件被动过（改名成功了？）：%v", err)
	}
	if ev := s.TakeEvents(); len(ev.ReadOnly) != 1 {
		t.Errorf("Events.ReadOnly = %v，想要一条", ev.ReadOnly)
	}
}

// TestSaveImageRefusesReadOnlyNote 钉只读的一篇不收新图：正文写不进去，那句引用就是
// 一个指向没人认领的文件的死链，而附件夹里多出一张再没人生效过的图。
func TestSaveImageRefusesReadOnlyNote(t *testing.T) {
	root := t.TempDir()
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	id := "aabbccddeeff0011"
	rel := ExternalRel(Layout{}, "端口清单", id)
	if err := writeFileAtomic(root, rel, []byte("# 端口清单\n\n正文")); err != nil {
		t.Fatal(err)
	}
	forceReadOnly(t, absUnder(root, rel))
	if _, err := SaveImage(root, Library{}, "", "端口清单", id, encodePNG(t, 40, 30)); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("只读的一篇该回 ErrReadOnly：%v", err)
	}
	// 附件夹一个字节都没落：图不该在只读的一篇旁边悄悄建出自己的目录。
	if _, err := os.Stat(absUnder(root, AssetsDirRel(Layout{}, "端口清单", id))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("附件夹被建出来了：%v", err)
	}
}

// TestHasImageExt 钉那张扩展名表本身：大小写、多段后缀、没有后缀。选文件的对话框与拖进
// 来那一步共用它，两处不一致会以「对话框里选得到的图，拖进来被说不是图」冒出来。
func TestHasImageExt(t *testing.T) {
	for _, name := range []string{"截图.PNG", "a.jpeg", "b.webp", "c.gif", "notes.tar.gz"} {
		want := !strings.HasSuffix(name, ".gz")
		if got := HasImageExt(name); got != want {
			t.Errorf("HasImageExt(%q) = %v，想要 %v", name, got, want)
		}
	}
	// 没后缀的（相册目录、以日期命名的文件）不算图，拖进来时连读都不读。
	for _, name := range []string{"photo", "2026-11-27", ".hidden", "C:\\notes"} {
		if HasImageExt(name) {
			t.Errorf("HasImageExt(%q) = true，它看着就不是一个图片文件", name)
		}
	}
	// ImageExts 给的是拷贝：改返回值不该把表改了（那会让下一支 .bmp 被当成图）。
	got := ImageExts()
	got[0] = "bmp"
	if ImageExts()[0] != "png" || HasImageExt("a.bmp") {
		t.Errorf("ImageExts 交出了共享的那份：%v", ImageExts())
	}
}
