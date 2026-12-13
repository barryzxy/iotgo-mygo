package notes

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// MaxFolderImport is the cap on .md files taken from an opened local folder.
// Matches ArcMD's draftFolder doc count limit spirit: protect the shared library.
const MaxFolderImport = 200

// FolderDoc is one Markdown file found under an opened local directory.
type FolderDoc struct {
	AbsPath string // absolute path to the .md
	RelPath string // path relative to the chosen root (slash-separated)
	Title   string
	Body    string
	// Raw 是盘上那一版原文，与 Title/Body 同一批字节读出来。挂载靠它算 Baseline：
	// Baseline 记的是「两边最后一次一致时那一份的哈希」（notes.go 的字段说明），而挂载
	// 那一刻的一致点是这个文件本身，不是 NoteMarkdown 重组出来的那一版。标题不是文件里的
	// H1、行尾是 CRLF、或正文首尾有空行时，两者并不相等，拿重组文本去哈希就等于给每一篇
	// 挂载的笔记预先记了一个对不上的基准。
	Raw string
}

// ScanFolderDocs walks root for .md / .markdown files (skips dot dirs and node_modules).
// When truncated is true, more files existed than MaxFolderImport.
func ScanFolderDocs(root string) (docs []FolderDoc, truncated bool, err error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "" {
		return nil, false, fmt.Errorf("notes: empty folder path")
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, false, err
	}
	if !info.IsDir() {
		return nil, false, fmt.Errorf("notes: %s is not a directory", root)
	}
	walkRoot := root
	if resolved, rerr := filepath.EvalSymlinks(root); rerr == nil {
		walkRoot = resolved
	}
	err = filepath.WalkDir(walkRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p == walkRoot {
				return nil
			}
			if strings.HasPrefix(name, ".") || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".md") && !strings.HasSuffix(lower, ".markdown") && !strings.HasSuffix(lower, ".mdx") {
			return nil
		}
		if strings.HasPrefix(name, ".") {
			return nil
		}
		if truncated {
			return nil
		}
		if len(docs) >= MaxFolderImport {
			truncated = true
			return nil
		}
		raw, readErr := os.ReadFile(p)
		if readErr != nil || len(raw) > MaxNotePayload {
			return nil
		}
		rel, relErr := filepath.Rel(walkRoot, p)
		if relErr != nil {
			return nil
		}
		content := string(raw)
		title, body := parseNoteFile(content, titleFromName(name))
		if title == "" {
			title = UntitledLabel
		}
		docs = append(docs, FolderDoc{
			AbsPath: p,
			RelPath: filepath.ToSlash(rel),
			Title:   title,
			Body:    body,
			Raw:     content,
		})
		return nil
	})
	return docs, truncated, err
}

// ImportFolderResult is what CopyFolderInto / MountFolderInto return.
type ImportFolderResult struct {
	FolderID  string
	NoteIDs   []string
	Truncated bool
	Count     int
}

// CopyFolderInto copies docs into the shared library under a new top-level folder
// named after the source directory basename (with collision suffix). Bodies and
// sidecar *.assets folders are copied; notes become normal library notes.
func CopyFolderInto(l Library, root, app, sourceDir string, docs []FolderDoc, truncated bool, now time.Time) (Library, ImportFolderResult, error) {
	base := segSafe(filepath.Base(filepath.Clean(sourceDir)))
	if base == "" {
		base = "Imported"
	}
	base = uniqueFolderName(l, "", base)
	out, top := NewFolder(l, "", base, now)
	res := ImportFolderResult{FolderID: top.ID, Truncated: truncated}
	folderByRel := map[string]string{"": top.ID}

	for _, doc := range docs {
		parent := ensureImportFolders(&out, folderByRel, top.ID, path.Dir(doc.RelPath), now)
		var n Note
		out, n = NewNote(out, parent, now)
		out = SetTitle(out, n.ID, doc.Title, now)
		if app != "" {
			out = SetAppSource(out, n.ID, app, now)
		}
		// 正文得等到知道文件落在哪个名字上才能定稿：附件夹与 .md 同名平级，而
		// CopyNoteAssetsBeside 把源目录那一夹「<源文件名>_assets/」复制成库里的新名字下面。
		// 正文里若还写着旧前缀，图就全碎在库外——而且碎得没人知道，因为文件确实在那儿。
		// wantedExternal 认的就是「还没落盘」那一格，算出来的正是 persistFiles 下一步要用的
		// 路径，所以重写与落名不会各说一套。
		//
		// 源路径先 ToSlash：rewriteAssetRefs 用的是 path 而不是 path/filepath（库内那一条
		// 相对路径本来就是斜杠分隔的），Windows 的反斜杠绝对路径递进去会整串当成一个基名，
		// 于是一个字符也不换。
		stored, _ := out.NoteByID(n.ID)
		out = SetBody(out, n.ID, rewriteAssetRefs(doc.Body, filepath.ToSlash(doc.AbsPath), wantedExternal(out, app, stored)), now)
		// Persist will assign External under notes/; we also copy assets next to the
		// eventual file after Save. Here we only stage content in the library.
		res.NoteIDs = append(res.NoteIDs, n.ID)
	}
	res.Count = len(res.NoteIDs)
	return out, res, nil
}

// MountFolderInto indexes docs as Origin-backed notes (no copy of .md bytes into
// the library). Edits write back to the original absolute paths.
func MountFolderInto(l Library, app, sourceDir string, docs []FolderDoc, truncated bool, now time.Time) (Library, ImportFolderResult, error) {
	base := segSafe(filepath.Base(filepath.Clean(sourceDir)))
	if base == "" {
		base = "Opened"
	}
	base = uniqueFolderName(l, "", base)
	out, top := NewFolder(l, "", base, now)
	res := ImportFolderResult{FolderID: top.ID, Truncated: truncated}
	folderByRel := map[string]string{"": top.ID}

	for _, doc := range docs {
		parent := ensureImportFolders(&out, folderByRel, top.ID, path.Dir(doc.RelPath), now)
		var n Note
		out, n = NewNote(out, parent, now)
		out = SetTitle(out, n.ID, doc.Title, now)
		out = SetBody(out, n.ID, doc.Body, now)
		if app != "" {
			out = SetAppSource(out, n.ID, app, now)
		}
		for i := range out.Notes {
			if out.Notes[i].ID == n.ID {
				out.Notes[i].Origin = doc.AbsPath
				// 基准取盘上原文的哈希，与 importOrphans 那一处（files_scan.go 里
				// Baseline: Hash(content)）同一个口径：哈希的对象必须是解析出 Title/Body
				// 的那一批字节，否则 adoptFiles 会把「刚挂载、谁都没动过」的每一篇都数成一次
				// 外部改动，noteContent 也会说「盘上那一份才是新的」。
				//
				// 拿不到原文就留空：空 Baseline 在 persistFiles 里就是「没有基准」，宁可下一轮
				// 老老实实在盘上写一遍，也不要用一个算错的哈希去替用户判定「外部没动过」。
				if raw := folderRawBytes(doc); raw != "" {
					out.Notes[i].Baseline = Hash(raw)
				}
				break
			}
		}
		res.NoteIDs = append(res.NoteIDs, n.ID)
	}
	res.Count = len(res.NoteIDs)
	return out, res, nil
}

// folderRawBytes 取挂载这一侧该当成「盘上现状」的字节。走 ScanFolderDocs 时 Raw 已经有了，
// 直接用；宿主手搓 FolderDoc（测试、或只挑了几篇来挂载）时按路径补读一次，免得挂载与读盘
// 之间那一次改动被算成我们写的。读不动就交回空串，交给调用方去决定「没有基准」怎么表达。
func folderRawBytes(doc FolderDoc) string {
	if doc.Raw != "" {
		return doc.Raw
	}
	raw, err := os.ReadFile(doc.AbsPath)
	if err != nil {
		return ""
	}
	return string(raw)
}

func uniqueFolderName(l Library, parent, name string) string {
	taken := map[string]bool{}
	for _, f := range l.Folders {
		if f.Parent == parent {
			taken[strings.ToLower(f.Name)] = true
		}
	}
	if !taken[strings.ToLower(name)] {
		return name
	}
	for i := 2; i < 1000; i++ {
		cand := fmt.Sprintf("%s (%d)", name, i)
		if !taken[strings.ToLower(cand)] {
			return cand
		}
	}
	return name + "-" + idSuffix(NewID())
}

func ensureImportFolders(l *Library, folderByRel map[string]string, topID, relDir string, now time.Time) string {
	relDir = path.Clean(strings.Trim(relDir, "/."))
	if relDir == "." || relDir == "" {
		return topID
	}
	if id, ok := folderByRel[relDir]; ok {
		return id
	}
	parentRel := path.Dir(relDir)
	if parentRel == "." {
		parentRel = ""
	}
	parentID := ensureImportFolders(l, folderByRel, topID, parentRel, now)
	name := path.Base(relDir)
	next, f := NewFolder(*l, parentID, name, now)
	*l = next
	folderByRel[relDir] = f.ID
	return f.ID
}

// CopyNoteAssetsBeside copies a source note's pictures next to the library
// External path after the note has been persisted. Best-effort: 文件名_assets/、
// 旧 *.assets、以及同层共享 assets/。
func CopyNoteAssetsBeside(libRoot, noteExternal, sourceMD string) error {
	if libRoot == "" || noteExternal == "" || sourceMD == "" {
		return nil
	}
	var first error
	stem := strings.TrimSuffix(sourceMD, filepath.Ext(sourceMD))
	dstStem := strings.TrimSuffix(noteExternal, ".md")
	for _, suf := range []string{AssetsSuffix, LegacyAssetsSuffix} {
		srcAssets := stem + suf
		if info, err := os.Stat(srcAssets); err != nil || !info.IsDir() {
			alt := sourceMD + suf
			if info, err := os.Stat(alt); err == nil && info.IsDir() {
				srcAssets = alt
			} else {
				continue
			}
		}
		if err := copyDir(srcAssets, absUnder(libRoot, dstStem+suf)); err != nil && first == nil {
			first = err
		}
	}
	srcShared := filepath.Join(filepath.Dir(sourceMD), SharedAssetsDirName)
	if info, err := os.Stat(srcShared); err == nil && info.IsDir() {
		dstShared := absUnder(libRoot, path.Dir(noteExternal)+"/"+SharedAssetsDirName)
		if err := copyDir(srcShared, dstShared); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, relErr := filepath.Rel(src, p)
		if relErr != nil {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
