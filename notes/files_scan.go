package notes

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// onDisk 是一篇正文文件现在的样子。present 与 sum 要分开说：「文件不在」与「文件在
// 但是空的」在冲突判定上是两件事——前者不留恢复副本（没东西可恢复），后者是真空。
type onDisk struct {
	content string
	sum     string
	present bool
}

// readDisk 读一篇正文文件现在的内容。not-exist 不算错，那是「还没落过盘」或
// 「人在盘上删了」，由调用方决定怎么解释。
func readDisk(root, rel string) (onDisk, error) {
	raw, err := os.ReadFile(absUnder(root, rel))
	if errors.Is(err, os.ErrNotExist) {
		return onDisk{}, nil
	}
	if err != nil {
		return onDisk{}, err
	}
	content := string(raw)
	return onDisk{content: content, sum: Hash(content), present: true}, nil
}

// adoptFiles 按索引里每一篇的 External 把磁盘正文读回一份快照。文件是唯一真本：
// Load、Refresh 与 Save 之前重读库里那一份都走它。
//
// 正文每次都从盘上读：索引里从来没有 Body（writeIndexFile 剔干净的），「哈希与基准相同
// 就跳过」等于把这一篇的正文留在空串上——那正是「打开笔记本看见一堆空白」的写法。
// Baseline 只用来计数：不相等才是真的外部改动，要说那一句。
//
// 缺文件时把正文清空而不保留快照里那一份：留着会让下一次保存把它当成「我们新写的」
// 重新一建，而人明明是把那个文件删了。索引本身照旧保留（不自动删），UI 说「文件不见了」。
func adoptFiles(root string, l Library, app string) (Library, int, []string) {
	out := l.Clone()
	adopted := 0
	var missing []string
	for i := range out.Notes {
		n := &out.Notes[i]
		if n.Origin != "" {
			got, err := readOrigin(n.Origin)
			if err != nil || !got.present {
				n.Body = ""
				missing = append(missing, n.ID)
				continue
			}
			if got.sum != n.Baseline {
				adopted++
				n.Baseline = got.sum
			}
			title, body := parseNoteFile(got.content, n.Title)
			n.Body = body
			if title != "" {
				n.Title = title
			}
			continue
		}
		if n.External == "" {
			// 还没落过盘的一篇（刚新建的、或旧 KV 库里迁进来的）：正文还在内存里，
			// 路径先算好，等 persistFiles 写出去。
			n.External = ExternalRel(LayoutOf(l, app, *n), n.Title, n.ID)
			continue
		}
		got, err := readDisk(root, n.External)
		if err != nil || !got.present {
			n.Body = ""
			missing = append(missing, n.ID)
			continue
		}
		if got.sum != n.Baseline {
			adopted++
			n.Baseline = got.sum
		}
		title, body := parseNoteFile(got.content, n.Title)
		n.Body = body
		if title != "" {
			n.Title = title
		}
	}
	return out, adopted, missing
}

// wantedExternal 是一篇现在（或下一步）该占的路径：还没落盘的一篇用规范形去算，因为
// persistFiles 下一步就会把它写到那儿。孤儿扫描与回收站都只认索引里那一条 External 的话，
// 「一个我们手上的新 ID 但同路径的文件」会被当成用户新建的一篇再收一遍（换个 ID，内容
// 照旧），而 trashRemoved 会把那个路径当成没人引用而误删。
func wantedExternal(l Library, app string, n Note) string {
	if n.Origin != "" {
		return "origin:" + n.Origin // not a library-relative path; keeps orphans from colliding
	}
	if n.External != "" {
		return n.External
	}
	return ExternalRel(LayoutOf(l, app, n), n.Title, n.ID)
}

// importOrphans 把 notes/ 下面（含分区与目录链各层）那些没被索引引用的 .md 收进库里。
// 这是「库在磁盘」的另一半：人在文件管理器里新建或拷进来的一篇，不开编辑器也该出现在
// 笔记本里。
//
// 必须递归：正文自打在 notes/<分区>/<目录链>/ 下面，只扫 notes/ 顶层就等于「在左栏建好
// 一层目录、把 .md 丢进去，笔记本里看不见它」。
//
// ID 取 sha256(路径 + 首行) 截断，不是随机号：同一个孤儿被两个 app 各自扫到时会算出
// 同一个 ID，按 ID 合并天然归一；而只要索引还引用着这个路径，下一轮扫描就不会重收一次。
//
// 跳过：点开头的目录与文件（恢复副本、锁）、*.assets 附件夹（那是别人的图，不是另一篇
// 正文）、超过单篇正文上限的（收进来会让整本库再也保存不了——宁可留在盘上不进库，也不
// 能坏一库）。
func importOrphans(root string, l Library, app string, now time.Time) (Library, int, []string) {
	referenced := make(map[string]bool, len(l.Notes))
	for _, n := range l.Notes {
		referenced[wantedExternal(l, app, n)] = true
	}
	found, err := scanNoteFiles(root)
	if err != nil {
		return l, 0, nil
	}
	out := l.Clone()
	var skipped []string
	for _, rel := range found {
		if referenced[rel] {
			continue
		}
		name := path.Base(rel)
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		if len(raw) > MaxNotePayload {
			skipped = append(skipped, name)
			continue
		}
		content := string(raw)
		id := shortHash(rel + "\x00" + firstLineOf(content))[:32]
		if _, ok := out.NoteByID(id); ok {
			referenced[rel] = true
			continue
		}
		// 目录链先落成库里的层再算序号：孤儿是「人自己在盘上建了目录」那一类，扫回来
		// 却挂在根上的话，下一次保存就把它搬出那一层，而盘上留下的那层空目录下一轮又会
		// 被当成新目录再收一次——两边来回改，人看到的是同一篇笔记在树里跳。
		//
		// 只认本 app 那一段分区下面的层：别人分区里的孤儿先挂到根上（External 仍留着
		// 那一段），persistFiles 算规范形时 partitionOf 认得它，不会重复再套一层。
		folder := linkFolderPath(&out, orphanDirSegs(rel), app)
		title, body := parseNoteFile(content, titleFromName(name))
		if title == "" {
			title = UntitledLabel
		}
		out.Notes = append(out.Notes, Note{
			ID:       id,
			Revision: NewID(),
			Folder:   folder,
			Title:    title,
			Body:     body,
			Order:    nextOrder(out.Notes, noteFolder, noteOrder, folder),
			Created:  stamp(now),
			Updated:  stamp(now),
			External: rel,
			Baseline: Hash(content),
		})
		referenced[rel] = true
	}
	return out, len(out.Notes) - len(l.Notes), skipped
}

// scanNoteFiles 递归列出 notes/ 下面所有像正文的 .md（库根下的相对路径，斜杠分隔）。
// 顺序按路径排：扫描结果要进库、要算 Order，两次扫出一前一后换着来会没完没了。
func scanNoteFiles(root string) ([]string, error) {
	top := filepath.Join(root, NotesDirName)
	var out []string
	err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// 某一支走不动（权限、正被人删）不算整次扫描失败：少收一篇比整本库读不出强。
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != top && skipScanDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, ".") {
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(out)
	return out, nil
}

// skipScanDir 认 notes/ 下面不该往里钻的目录：点开头的（恢复副本那一路）与附件夹
// （*_assets / 旧 *.assets / 共享 assets/，里面的图属于旁边的 .md，不是另一篇正文）。
func skipScanDir(name string) bool {
	return strings.HasPrefix(name, ".") || skipAssetDir(name)
}

// orphanDirSegs 是一条 External 在 notes/ 下面、文件名以外的那几段目录。
func orphanDirSegs(rel string) []string {
	dir := path.Dir(strings.TrimPrefix(rel, NotesDirName+"/"))
	if dir == "." || dir == "/" || dir == "" {
		return nil
	}
	return strings.Split(dir, "/")
}

// splitOrphanDirs 把孤儿所在的目录段读成「分区 + 目录链」。孤儿还没有索引可问，唯一
// 问得出的是本 app 的名：第一层与它相同，后面那些就全是左栏的层；不同，说明这支躺在
// 别人的分区里（或就是 notes/ 顶层老形状），链一概不认。
//
// 宁可少认一层也不能多认：把别人的分区当自己的目录，等于把这些笔记挂进本 app 的树，
// 下一次保存就把它们搬进自己的分区；少认一层则只是先挂到根上，盘上那一段还留在
// External 里，persistFiles 认得它（partitionOf），搬家时不会重复套一层。
func splitOrphanDirs(segs []string, current string) []string {
	if len(segs) == 0 || current == "" || segs[0] != current {
		return nil
	}
	return segs[1:]
}

// linkFolderPath 沿着目录链找层、缺哪层就补哪层，返回最深那一层的 ID（空链返回根）。
// 复用同父同名的那一层，否则每扫一次盘就多出一组同名目录。
func linkFolderPath(l *Library, segs []string, current string) string {
	parent := ""
	for _, seg := range splitOrphanDirs(segs, current) {
		found := ""
		for _, f := range l.Folders {
			if f.Parent == parent && segSafe(f.Name) == seg {
				found = f.ID
				break
			}
		}
		if found == "" {
			found = NewID()
			l.Folders = append(l.Folders, Folder{
				ID:     found,
				Name:   seg,
				Parent: parent,
				Order:  nextOrder(l.Folders, folderParent, folderOrder, parent),
			})
		}
		parent = found
	}
	return parent
}

// firstLineOf 取一句文本的第一行（不含换行）。孤儿 ID 用它而不是全文：人在被扫进来
// 之前改了一句话不该变成两篇笔记，而首行（H1）恰恰是最稳的那一句。
func firstLineOf(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(line)
}
