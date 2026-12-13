package notes

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

// 导出一篇或整本要算的东西都在这一档：文件名的洗字符与去重、单篇该写出去的字节、
// 整本该摊成的层级路径、以及压成 zip。设计照 motty 的 notes_files.go（取证见 竞品.md
// §11.1 第 7 条，落地偏差见 §11.5），UI 只负责问人要到哪个路径。
//
// 为什么不在 internal/app 里就地算：这一串规则全是「给一个名字，什么时候会撞、撞了
// 叫什么」，只有纯函数才能测到底；而它在窗口那一层每多一行,下一个人就得先在头脑里
// 跑一遍帧循环才知道它什么时候被调用。

// MaxExportBase 是文件名词干的长度上限，按字符算而不是按字节。标题是人随手写的一句话，
// 可能长得没边，而文件系统对名字的限制按字符数走；motty 切的是字节再用 ToValidUTF8 补掉
// 半个字，那会把中文标题末尾那个字直接吞掉，所以这里改成切字符。
const MaxExportBase = 120

// exportIllegal 是不能进文件名的字符：Windows 保留的那九个。斜杠与反斜杠尤其要紧——
// zip 条目里它们是层级分隔符，留着就等于让一篇笔记自己改写自己落在哪一层。
const exportIllegal = `/\:*?"<>|`

// exportBase 把一句标题洗成一个能落盘的文件名词干：控制字符与那九个保留字换成下划线，
// 去掉首尾空白与句点，空了退回占位串，超过 MaxExportBase 截断。
//
// 换下划线而不是删掉是照 motty：删掉会把 "a/b" 与 "ab" 洗成同一个名字，于是两篇不同的
// 笔记在磁盘上撞成一个文件，而后写的那一个盖掉前一个——那比名字难看严重得多。
//
// 截断之后再 trim 一次尾部：砍下来的尾巴可能正好是个空格或句点，而 Windows 会静悄悄
// 去掉名字末尾的空白与点，"x" 与 "x." 就会在磁盘上合成一个。截完不会再变空：
// 上面那一行 trim 已经保证首个字符不是空白也不是句点，砍掉尾巴砍不到它。
func exportBase(title string) string {
	v := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(exportIllegal, r) {
			return '_'
		}
		return r
	}, title)
	v = strings.Trim(strings.TrimSpace(v), ". ")
	if v == "" {
		return UntitledLabel
	}
	if runes := []rune(v); len(runes) > MaxExportBase {
		v = strings.Trim(string(runes[:MaxExportBase]), ". ")
	}
	return v
}

// ExportFilename 是一篇该写出去的文件名（带 .md）。保存对话框里那一句默认名字走它，
// 让人一眼看见自己要落盘的是哪一篇。
func ExportFilename(title string) string { return exportBase(title) + ".md" }

// exportUnique 在一个目录已经用过的名字集合里给一个词干补上 " (2)"、" (3)"……直到不重。
//
// 集合按小写记：Windows 与 macOS 默认的文件系统都不区分大小写，"Note.md" 与 "note.md"
// 落进同一个目录就是一个文件盖掉另一个，而那正是「导出了 20 篇只剩 18 个」的成因。
//
// 补了号的名字可以越过 120 那个上限：上限管的是标题本身该有多长，而这里是同一篇的
// 第几份拷贝，把它也削回去就会削掉人自己写的字。
func exportUnique(base string, taken map[string]bool) string {
	name := base
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = fmt.Sprintf("%s (%d)", base, i)
	}
	taken[strings.ToLower(name)] = true
	return name
}

// NoteMarkdown 是一篇该写出去的字节。标题是单独一格（标题框里那一句），正文里通常没有
// 它，所以最前面补一行 H1——否则一个 .md 打开来没有题，而树里那一行明明有。
//
// 正文自己已经以同一句 H1 开头时不补：补了就是两行一样的题，而下一次把这个文件读回来
// （n4 磁盘 .md 那一路）会看见库里从来没有过的一行。
//
// 结尾不补换行：写出去的就是这一个串，以后 baseline 比对的也正是它的哈希。多补一个
// "\n" 会让「文件根本没被人动过」也读成「磁盘上那份变了」。
func NoteMarkdown(title, body string) string {
	t := strings.TrimSpace(title)
	// 库里那句 "Untitled" 是空标题的占位串（noteFlush 与树里那一行都用它），不是人写的
	// 题：把它补成 H1 就成了一个名字叫 Untitled 的题，读回来还会当成正文。
	if t == "" || t == UntitledLabel {
		return body
	}
	if strings.TrimSpace(body) == "" {
		return "# " + t
	}
	if got, ok := firstH1(body); ok && got == t {
		return body
	}
	return "# " + t + "\n\n" + body
}

// firstH1 取正文里第一个非空行上的 H1 文字。只认第一个非空行，而且只认恰好一个 #
// 后面跟空白的那一行："## x" 是第二级标题，"#tag" 是一个话题，正文中段的 "# x" 说明
// 它不是这篇的题。认错了就会把两行不同的字当成同一句，白跳过该补的题。
func firstH1(body string) (string, bool) {
	for _, line := range strings.Split(body, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		hashes := 0
		for hashes < len(s) && s[hashes] == '#' {
			hashes++
		}
		if hashes != 1 || hashes >= len(s) || (s[hashes] != ' ' && s[hashes] != '\t') {
			return "", false
		}
		return strings.TrimSpace(s[hashes:]), true
	}
	return "", false
}

// ExportFile 是一个该写出去的文件：Path 用 / 分隔（zip 条目里的规范写法），Body 是
// NoteMarkdown 算出来的那一份。
type ExportFile struct {
	Path string
	Body string
}

// exportTrail 把 FolderPath 那一条斜杠路径洗成 zip 里的目录前缀。
//
// 先按 / 切开再逐段洗：名字里本来就带斜杠的文件夹会被摊成两层。这是故意的——洗字符只能
// 把已有的分隔符变成下划线，而「先切开」才能保证每一段都不是 ".."，也就不会让人用一个
// 文件夹名走到导出目录的外面。段被洗成空时 exportBase 自己退回占位串，路径上不会留空段。
func exportTrail(path string) string {
	if path == "" {
		return ""
	}
	parts := strings.Split(path, "/")
	for i, one := range parts {
		parts[i] = exportBase(one)
	}
	return strings.Join(parts, "/")
}

// noteContent 取一篇该写出去的字节。
//
// 库在磁盘以后导出的正文得从 External 那个文件读——内存快照只是上一次读写的结果，
// 人在外部编辑器里改过的那一版只有盘上有。但也不是一把拿盘上的：盘上那份恰好就是
// 基准里的那一版时，内存里那一句可能是 WithDrafts 顶上来的未落盘草稿——那边说得很明白，
// 库写不进去时人更要能把自己写的字拿走，这时候拿盘上那份旧的导出就是丢稿。
func noteContent(root string, n Note) string {
	fromMemory := NoteMarkdown(n.Title, n.Body)
	if n.Origin != "" {
		raw, err := os.ReadFile(n.Origin)
		if err != nil {
			return fromMemory
		}
		if n.Baseline != "" && Hash(string(raw)) != n.Baseline {
			return string(raw)
		}
		return fromMemory
	}
	if root == "" || n.External == "" {
		return fromMemory
	}
	raw, err := os.ReadFile(absUnder(root, n.External))
	if err != nil {
		return fromMemory // 还没落盘（或文件不在了）：快照那一份总比空白强
	}
	if n.Baseline != "" && Hash(string(raw)) != n.Baseline {
		return string(raw)
	}
	return fromMemory
}

// assetExports 把一篇的附件摊成导出条目：*_assets（及旧 *.assets）整夹带上，导出名跟着
// .md 洗过的基名走；共享 assets/ 只带正文里引用到的那几张。读不动的跳过。
func assetExports(root string, n Note, mdPath string) []ExportFile {
	if root == "" || n.External == "" {
		return nil
	}
	var out []ExportFile
	out = append(out, sidecarAssetExports(root, n, mdPath, AssetsSuffix)...)
	out = append(out, sidecarAssetExports(root, n, mdPath, LegacyAssetsSuffix)...)
	out = append(out, sharedAssetExports(root, n, mdPath)...)
	return out
}

func sidecarAssetExports(root string, n Note, mdPath, suffix string) []ExportFile {
	stem := strings.TrimSuffix(path.Base(n.External), ".md")
	dirRel := path.Dir(n.External) + "/" + stem + suffix
	abs := absUnder(root, dirRel)
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return nil
	}
	base := strings.TrimSuffix(mdPath, ".md") + suffix
	var out []ExportFile
	_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(abs, p)
		if relErr != nil {
			return nil
		}
		raw, readErr := os.ReadFile(p)
		if readErr != nil {
			return nil
		}
		out = append(out, ExportFile{Path: base + "/" + filepath.ToSlash(rel), Body: string(raw)})
		return nil
	})
	return out
}

func sharedAssetExports(root string, n Note, mdPath string) []ExportFile {
	content := noteContent(root, n)
	noteDir := absUnder(root, path.Dir(n.External))
	exportDir := path.Dir(mdPath)
	if exportDir == "." {
		exportDir = ""
	}
	var out []ExportFile
	seen := map[string]bool{}
	for _, ref := range sharedAssetRefs(content) {
		if seen[ref] {
			continue
		}
		seen[ref] = true
		raw, err := os.ReadFile(filepath.Join(noteDir, filepath.FromSlash(ref)))
		if err != nil {
			continue
		}
		entry := ref
		if exportDir != "" {
			entry = exportDir + "/" + ref
		}
		out = append(out, ExportFile{Path: entry, Body: string(raw)})
	}
	return out
}

// exportedContent 是一篇该写出去的正文，附带上把附件目录前缀换成导出里那一个名字。
//
// 库里的附件夹叫 <标题>-<id8>_assets/，而导出给人看的是人类名字（不带 ID 尾巴，重名才补
// " (2)"）：不跟着换那一句前缀，解出来就是一堆打不开的图。
func exportedContent(root string, n Note, name string) string {
	content := noteContent(root, n)
	if n.External != "" {
		content = rewriteAssetRefs(content, n.External, name)
	}
	return content
}

// NoteContent 是「只导这一篇」要写出去的那一份字节：正文优先从盘上的 External 读，
// 附件引用跟着换成 ExportFilename 那一个名字。与 LibraryFiles 用的是同一个算式，所以
// 单导一篇与整本打包不会给出两份不同的字。
func NoteContent(root string, n Note) string {
	return exportedContent(root, n, ExportFilename(n.Title))
}

// LibraryFiles 把整本摊成一组带层级路径的文件，顺序与树里看见的一样：同层文件夹在前、
// 笔记先钉住的再按 Order。
//
// root 是共享库目录：正文与附件都从那里读（单一真本在盘上）。空 root 退回快照里的正文
// 且不带附件——纯算式单测与还没建过库的那一路还得有东西可写。
//
// 顺序要紧：zip 里谁在前就是别人解压以后浏览的顺序，人不该在文件里看见又一棵排法不同的
// 树。所以要「全部展开」再摊一次——Flatten 按展开状态决定下不下钻，而导出没有「折叠着就
// 不导出」这一说。
//
// 去重按「同一目录里不重名」：两个父链不同但同名的文件夹（两处都有 "机房"）各有各的名单，
// 不会互相挤掉。
//
// 树里走不到的那几篇（父链成环、或文件夹已经不在了）补在末尾并落在根上：库里出现这两种
// 只剩数据坏了这一种可能，而「导出了 20 篇、解压只剩 18 个」比顺序难看严重得多。
func LibraryFiles(root string, l Library) []ExportFile {
	expanded := make(map[string]bool, len(l.Folders))
	for _, f := range l.Folders {
		expanded[f.ID] = true
	}
	// 先按树拿顺序，再把树里没露面的篇补上（理由见上面那段注释）。
	seen := make(map[string]bool, len(l.Notes))
	order := make([]string, 0, len(l.Notes))
	add := func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		order = append(order, id)
	}
	for _, row := range Flatten(l, TreeOptions{Expanded: expanded}) {
		if !row.Folder {
			add(row.ID)
		}
	}
	for _, n := range l.Notes {
		add(n.ID)
	}
	taken := map[string]map[string]bool{}
	var out []ExportFile
	for _, id := range order {
		n, ok := l.NoteByID(id)
		if !ok {
			continue
		}
		dir := ""
		if n.Folder != "" {
			if p, ok := FolderPath(l, n.Folder); ok {
				dir = exportTrail(p)
			}
		}
		used := taken[dir]
		if used == nil {
			used = map[string]bool{}
			taken[dir] = used
		}
		name := exportUnique(exportBase(n.Title), used) + ".md"
		if dir != "" {
			name = dir + "/" + name
		}
		out = append(out, ExportFile{Path: name, Body: exportedContent(root, n, name)})
		out = append(out, assetExports(root, n, name)...)
	}
	return out
}

// LibraryZip 把整本压成 notes.zip 的那一份字节。层级与去重都在 LibraryFiles 里算，
// 这一档只压。返回字节而不是直接写盘：对话框落在哪儿是 UI 的事，而那一步在测试里
// 造不出来，也不该为它开一个缝。
//
// 它压的是「库里的篇」而不是整个库根：.trash/ 与 .drafts/ 因此天然不进包——前者是给
// 本机反悔用的，后者是未存下来的编辑（带时间戳与窗口名），都不是文稿内容。
func LibraryZip(root string, l Library) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, one := range LibraryFiles(root, l) {
		w, err := z.Create(one.Path)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(w, one.Body); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WithDrafts 把编辑器里那几份现值顶到库的快照上，返回一份只为导出用的库。
//
// 为什么要有它：导出读的是屏幕上那一本，不是「上一次写盘成功的那一本」。库写不进去时
// （警告条那一句）人更要能把自己写的字拿走，所以导出既不用先 flush，也不会因为 flush
// 失败而什么都不给。它不改库也不落盘。
func WithDrafts(l Library, drafts func(id string) (title, body string, ok bool)) Library {
	if drafts == nil {
		return l
	}
	out := l.Clone()
	for i := range out.Notes {
		t, b, ok := drafts(out.Notes[i].ID)
		if !ok {
			continue
		}
		if t == "" {
			// 标题框清空了：树上那一行显示的仍是占位串，flush 也会把占位串写进库，
			// 所以导出跟着屏幕走而不是留着一个空标题。
			t = UntitledLabel
		}
		out.Notes[i].Title = t
		out.Notes[i].Body = b
	}
	return out
}
