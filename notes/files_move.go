package notes

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// renameNoteFile 改标题时把 .md 与其附件夹一起挪过去。目标已经存在时不当失败：
// 那只能是一轮崩溃留下的同名文件，覆盖它与我们要写的这一版不一致，由恢复副本兼。
func renameNoteFile(root, fromRel, toRel string) error {
	src, dst := absUnder(root, fromRel), absUnder(root, toRel)
	if _, err := os.Stat(src); err != nil {
		return nil // 本来就不在（盘上被删了）：写新路径时会一并建出来
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	fromAssets := strings.TrimSuffix(src, ".md") + AssetsSuffix
	toAssets := strings.TrimSuffix(dst, ".md") + AssetsSuffix
	if _, err := os.Stat(fromAssets); err == nil {
		if err := os.Rename(fromAssets, toAssets); err != nil {
			return err
		}
	}
	return nil
}

// rewriteAssetRefs 把正文里那一段附件目录前缀换成新的。
//
// 为什么需要这一步：附件夹与 .md 同名平级（liubai 的布局），所以上面那次 os.Rename
// 之后，正文里每一张图的引用都指向一个已经不存在的目录名。不重写就是改一次标题、
// 全篇图片碎掉——「目录名与文件基名同源派生」买来的那份自包含，代价就是改名要一起动。
func rewriteAssetRefs(body, fromRel, toRel string) string {
	old := strings.TrimSuffix(path.Base(fromRel), ".md") + AssetsSuffix
	fresh := strings.TrimSuffix(path.Base(toRel), ".md") + AssetsSuffix
	if old == "" || fresh == "" || old == fresh {
		return body
	}
	return strings.ReplaceAll(body, old+"/", fresh+"/")
}

// fileStamp 是恢复副本名字里的时间：紧凑到没有分隔符的那一版。RFC3339 带冒号，
// Windows 的文件名不收（exportIllegal 里那九个字符就是同一件事）。
func fileStamp(t time.Time) string {
	return t.UTC().Format("20060102-150405")
}

// writeRecovery 把盘上那一版存成恢复副本。名字点开头：孤儿扫描跳过点开头的 .md，
// 否则一次冲突就会多出一篇「外部改动」的笔记，而它本来只是同一篇的旧版本。
//
// 那一段英文字面量不进 i18n：这个包只依赖标准库，两个分支的副本要逐字节对账，而
// internal/i18n 带着各分支的 import 路径。它是磁盘上的文件名，不是界面串。
func writeRecovery(root, rel, content string) error {
	dir, base := path.Split(rel)
	name := recoveryPrefix + strings.TrimSuffix(base, ".md") + "-external-edit-" + fileStamp(time.Now()) + ".md"
	return writeFileAtomic(root, dir+name, []byte(content))
}

// relocateMoved 把「索引里的路径被显式换过」的那些篇的文件先挪过去，返回刷过的库与没挪成
// 的那几支（源文件只读）。写这一句的只有 SetPartition：改标题、改目录链都不碰索引里的路径，
// 它们由 persistFiles 按派生值比对着搬。
//
// 为什么单独排一步而不是交给 persistFiles：换档那一篇的新路径本身就是派生值
// （LayoutOf 认的第一段就是路径那一段），persistFiles 因此只会说「路径已经对了」而不动文件；
// 老位置那支 .md 于是变成一支没人引用的文件，而排在前头的孤儿扫描把没引用的当成用户新丢进
// 来的又收一篇。顺序与「先请出 notes/ 再收孤儿」是同一条道理。
//
// 只读的一支连路径也不留在新处：索引说搬了而盘上没搬，下一轮读盘会把人自己在文件管理器里
// 的改动读成一次外部编辑。路径退回基准那一句，同时报一句只读，与改名挪不动时同一个说法。
func relocateMoved(root string, base, next Library) (Library, []string, error) {
	out := next.Clone()
	var readOnly []string
	for i := range out.Notes {
		n := &out.Notes[i]
		old, had := base.NoteByID(n.ID)
		if !had || n.External == "" || old.External == "" || old.External == n.External {
			continue
		}
		if fileIsReadOnly(root, old.External) {
			readOnly = append(readOnly, old.External)
			n.External = old.External
			continue
		}
		// 老位置本来就没文件（人在盘上删了它）：renameNoteFile 直接回 nil，等新路径上
		// 写出去，与 persistFiles 对缺文件的处理一致。
		if err := renameNoteFile(root, old.External, n.External); err != nil {
			return out, readOnly, err
		}
	}
	return out, readOnly, nil
}

// needsRelocate 问这本库里是不是还有正文没站在它该站的那一层（老库那批平摊在 notes/
// 顶层的、或目录链改过却没搬过的）。persistFiles 本来就按篇惰性搬——改一次标题才挪一次，
// 所以这一问只用来决定「启动时要不要为搬家专门跑一次提交」。
//
// 只读的那一支不算：它在盘上搬不动（persistFiles 会连改名都跳过），留着它就等于每次
// 启动都白跑一趟全量提交，而那趟提交永远不会让这一问变成否。
func needsRelocate(root string, l Library, app string) bool {
	for _, n := range l.Notes {
		want := ExternalRel(LayoutOf(l, app, n), n.Title, n.ID)
		if n.External == want || fileIsReadOnly(root, n.External) {
			continue
		}
		return true
	}
	return false
}

// persistFiles 把 next 里每一篇的正文落到它的 .md，并按实际写出去的内容刷 Baseline。
// 先改名再写盘：标题改了，新名字与新内容必须落在同一个路径上，反过来会先造出一个
// 孤儿再把它捡回来。
//
// base 是这一次写盘的基准（我们上一次读到或写出的那一版快照），只用来判冲突：
// 盘上那份 ≠ 基准记的哈希 → 外部动过；而这一篇本来就在基准里 → 我们手上也有自己的
// 改动。两边都动过就按「最后一笔为准」写我们这一版，同时把盘上那份留成恢复副本——
// 不悄悄丢稿，也不弹模态拦人。
//
// 返回刷过 External/Baseline 的库、冲突篇数、以及因为盘上只读而被跳过的那几支相对路径。
//
// 只读的那一篇什么都不改（路径、Baseline 都留在原处）：改了索引就是「索引说我们存了，
// 盘上还是旧的那一版」，而下一轮读盘会把用户自己的内容当成一次外部改动。宁可每轮都说
// 一句「这篇是只读的」，也不让用户以为已经存上了。
func persistFiles(root string, base Library, next Library, app string) (Library, int, []string, error) {
	out := next.Clone()
	conflicts := 0
	var readOnly []string
	for i := range out.Notes {
		n := &out.Notes[i]
		old, had := base.NoteByID(n.ID)
		want := ExternalRel(LayoutOf(next, app, *n), n.Title, n.ID)
		if n.External == "" {
			n.External = want
		}
		if n.External != want {
			if fileIsReadOnly(root, n.External) {
				// 改名也是写盘（而且连带搜附件夹、重写正文里的引用串），只读的一篇连这点
				// 都不做：那样会留下「索引改了名、文件还叫旧名」的分裂状态。
				readOnly = append(readOnly, n.External)
				continue
			}
			if err := renameNoteFile(root, n.External, want); err != nil {
				return out, conflicts, readOnly, err
			}
			n.Body = rewriteAssetRefs(n.Body, n.External, want)
			n.External = want
		}
		content := NoteMarkdown(n.Title, n.Body)
		got, err := readDisk(root, n.External)
		if err != nil {
			return out, conflicts, readOnly, err
		}
		if got.present && got.content == content {
			n.Baseline = got.sum
			continue
		}
		if had && old.Baseline != "" && !got.present && n.Body == "" {
			// 人在盘上删了这个文件，而应用侧这一篇没写过新内容：别造一个只有标题的
			// 文件回去，那会把「我删了它」读成「它自己又长回来了」。索引里留着这一篇
			// 与旧 Baseline，UI 继续说「文件不见了」。
			continue
		}
		if fileIsReadOnly(root, n.External) {
			// 上面那两条已经挑走了「内容本来就一样」与「根本不需要写」，走到这里就是
			// 真要写一笔：只读的拦下，磁盘上那一版一个字不动。
			readOnly = append(readOnly, n.External)
			continue
		}
		if had && got.present && got.sum != old.Baseline {
			if err := writeRecovery(root, n.External, got.content); err != nil {
				return out, conflicts, readOnly, err
			}
			conflicts++
		}
		if err := writeFileAtomic(root, n.External, []byte(content)); err != nil {
			return out, conflicts, readOnly, err
		}
		n.Baseline = Hash(content)
	}
	return out, conflicts, readOnly, nil
}

// trashRemoved 把「基准里有、写出去的这份没了」的篇挑进 .trash/，返回挪不动的文件。
//
// 为什么按基准而不是一扫 notes/ 里的孤儿：孤儿扫描会把任何没被引用的 .md 当「用户新
// 丢进来的文件」再收一篇进来，所以删除必须先把文件请出 notes/——留下就是「删了又冒
// 出来」。挪不动则宁可只断引用：日志里那句交给 UI 的 Events.Stuck 说，悄悄删文件不能接受。
func trashRemoved(root string, base Library, next Library, app string) []string {
	kept := make(map[string]bool, len(next.Notes))
	for _, n := range next.Notes {
		kept[n.ID] = true
		// 路径也算：索引重建后同一支文件已有新 ID 在用，而还没落盘的那一篇占的正是它
		// 将名下的那个规范形路径。
		kept["@"+wantedExternal(next, app, n)] = true
	}
	var stuck []string
	for _, n := range base.Notes {
		if kept[n.ID] {
			continue
		}
		rel := n.External
		if rel == "" {
			rel = ExternalRel(LayoutOf(next, app, n), n.Title, n.ID)
		}
		if kept["@"+rel] {
			continue
		}
		if err := moveToTrash(root, rel); err != nil {
			stuck = append(stuck, rel)
		}
	}
	return stuck
}
