package notes

import (
	"fmt"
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

// SetPartition 把一篇改放到 notes/ 下面的另一档分区（左栏拖到分区那一行上）。改的是
// 两处彼此咬合的事实：磁盘上那一段（External 的第一层）与来源标签。
//
// 两段都得改：分区判据是「盘上已在的那一段 → 来源标签 → 当前 app」（partitionOf），
// 只改标签的那一句盘上不认，下一次保存算出来还是老分区，拖了等于没拖；只改路径而标签
// 留在旧 app，是把这篇的来路改了口——那一句跟着笔记走（拷进另一本库也还认得谁写的）。
//
// 路径换了而文件还在老地方，是保存那一步的 relocateMoved 负责挪：它排在校验之后、收孤儿
// 之前，因为老位置那支 .md 在新路径写出来之前一直「没人引用」，晚一步就会被当成用户新丢
// 进来的又收一篇。
//
// ok 为 false 的三种情形：库里没有这一篇；目标名洗不成目录段（segSafe 认不动的、"." 与
// ".."）；它本来就站在那一档上——含目标就是左栏目录落成的那一层（chainHead），把它当分区
// 会在人家外面再套一层自己的名。不动 Order：换分区不改变同层里的次序。
func SetPartition(l Library, id, part string, now time.Time) (Library, bool) {
	out := l.Clone()
	at := slices.IndexFunc(out.Notes, func(n Note) bool { return n.ID == id })
	clean := segSafe(part)
	if at < 0 || clean == "" {
		return l, false
	}
	n := &out.Notes[at]
	if n.Origin != "" {
		return l, false // mounted notes stay outside the library partition tree
	}
	chain, ok := FolderPath(out, n.Folder)
	if !ok {
		chain = ""
	}
	if clean == chainHead(chain) || clean == partitionOf(n.External, chain, AppTagOf(n.Tags), "") {
		return l, false
	}
	// 只有「第一段确实是个分区段」时才需要改写它（判据与 partitionOf 逐条对齐：点开
	// 头的洗不出名、notes/ 顶层那一支、以及左栏目录落成的那层都不算）。剩下几种本来
	// 就不受盘上那一段支配，改标签就够：派生值会算出新路径，保存时那一步原有的比对
	// 会把文件搬过去。硬套一层反而会把左栏目录那层吃掉。
	if rest, under := strings.CutPrefix(n.External, NotesDirName+"/"); under {
		if seg, tail, deeper := strings.Cut(rest, "/"); deeper && segSafe(seg) != "" && seg != chainHead(chain) {
			n.External = NotesDirName + "/" + clean + "/" + tail
		}
	}
	n.Tags = replaceAppTag(n.Tags, clean)
	n.Updated = stamp(now)
	return out, true
}

// checkExternalPath 认一条 External 是不是「库根下 notes/ 里的一支」。
//
// 只允许 notes/ 开头、段里没有 ".."、且已经是规范形式（path.Clean 不动它）：索引是
// 给用户看过甚至手改过的 JSON，一个 "../app.db" 就能让「删一篇」变成「删邻居」，
// 所以这条路在 Validate 里就挡死，而不是等落盘那一步才发现。
func checkExternalPath(rel string) error {
	if rel == "" {
		return nil
	}
	if path.IsAbs(rel) || filepath.IsAbs(rel) {
		return fmt.Errorf("external path %q must be relative", rel)
	}
	if path.Clean(rel) != rel {
		return fmt.Errorf("external path %q is not clean", rel)
	}
	first, rest, _ := strings.Cut(rel, "/")
	if first != NotesDirName || rest == "" {
		return fmt.Errorf("external path %q must live under %s/", rel, NotesDirName)
	}
	for _, seg := range strings.Split(rest, "/") {
		if seg == ".." || seg == "" {
			return fmt.Errorf("external path %q walks out of the library", rel)
		}
	}
	return nil
}

// absUnder 把一条相对路径落到库根下面。调用前一定先过 checkExternalPath。
func absUnder(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}

// EnsureDirs 把库根的骨架立起来（notes/ 要有，.trash/ 到了扔的时候再建）。
func EnsureDirs(root string) error {
	return os.MkdirAll(filepath.Join(root, NotesDirName), 0o700)
}

// folderDirs 是左栏那棵树在盘上该占的目录集合（库根下的相对路径，斜杠分隔）。
//
// 一层目录站哪走的是与正文同一个算式（Layout.DirRel）：只要两边各拼各的，改名、挪层、
// 扫孤儿就会算出三个互不相同的位置，而每一种都只表现为「目录不见了」。
// app 为空时干脆不落层——那是没解析出数据目录的环境与纯算式单测，在 notes/ 里凭空建出
// 一堆目录比不建更难收拾（pruneFolderDirs 也会跟着去收它们）。
func folderDirs(l Library, app string) map[string]bool {
	out := map[string]bool{}
	if app == "" {
		return out
	}
	for _, f := range l.Folders {
		chain, ok := FolderPath(l, f.ID)
		if !ok {
			continue // 父链成环：连它该站哪儿都说不清，宁可不建
		}
		out[Layout{App: app, Folder: chain}.DirRel()] = true
	}
	return out
}

// ensureFolderDirs 把索引里的每一层目录在盘上立起来。空目录也要立：人在文件管理器里
// 看得见它，才敢直接把 .md 丢进去——「左栏目录就是盘上目录」说的是双向。
func ensureFolderDirs(root, app string, l Library) error {
	if root == "" {
		return nil
	}
	for dir := range folderDirs(l, app) {
		if err := os.MkdirAll(absUnder(root, dir), 0o700); err != nil {
			return err
		}
	}
	return nil
}

// pruneFolderDirs 收掉盘上那些「索引里已经没有对应层」的空目录：改一次名、删一层、
// 把笔记挪走之后留下的壳。返回收掉了几层。
//
// 只删空的那一支：目录里还有东西就说明它属于某篇还没搬走的笔记、某个附件夹，或干脆是
// 用户自己放的——那些都不归这个包管。深的先试，父层只有在子层收掉之后才可能空出来。
func pruneFolderDirs(root, app string, l Library) int {
	if root == "" || app == "" {
		return 0
	}
	want := folderDirs(l, app)
	top := Layout{App: app}.DirRel() // notes/<分区>：它是这一支的根，本身不是左栏的层
	var dirs []string
	// 走回调那支的错都在闭包里吞了，外层只剩「整个分区根都读不动」：那就当没有
	// 多余层可收——修剪是顺带卫生，不该成为别的事的失败原因。
	_ = filepath.WalkDir(absUnder(root, top), func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		slash := filepath.ToSlash(rel)
		if slash == top || hiddenTrail(slash) {
			return nil
		}
		dirs = append(dirs, slash)
		return nil
	})
	slices.SortFunc(dirs, func(a, b string) int { return strings.Count(b, "/") - strings.Count(a, "/") })
	var pruned int
	for _, rel := range dirs {
		if want[rel] || !dirIsEmpty(absUnder(root, rel)) {
			continue
		}
		if err := os.Remove(absUnder(root, rel)); err == nil {
			pruned++
		}
	}
	return pruned
}

// hiddenTrail 认一条相对路径里有没有点开头的段或附件夹：那些不是左栏的层，收掉就是动
// 恢复副本或别人的图。
func hiddenTrail(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if strings.HasPrefix(seg, ".") || skipAssetDir(seg) {
			return true
		}
	}
	return false
}

// dirIsEmpty 看一个目录是不是真空着（读不动当作不空：说不清就什么都别删）。
func dirIsEmpty(abs string) bool {
	entries, err := os.ReadDir(abs)
	return err == nil && len(entries) == 0
}

// writeFileAtomic 用「同目录临时文件 + rename」替换目标：POSIX 与 Windows 的 rename
// 对已存在的目标是覆盖，而直接 WriteFile 会在半路断电时留下半篇——一个只有前一半字的
// .md 比保存失败更难解释，人会在下一次打开时以为丢了后半篇。
func writeFileAtomic(root, rel string, data []byte) error {
	return writeFileAtomicAt(absUnder(root, rel), data)
}

// writeFileAtomicAt 是同一条「同目录临时文件 + rename」写法，只是目标已经是一个绝对路径。
// 挂载那一篇的正文在库外，它的附件夹也得跟着落在旁边：那一条路径不归库根管，拿
// writeFileAtomic 递过去会被 absUnder 拼到库里去。
func writeFileAtomicAt(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	tmp := target + ".tmp-" + idSuffix(NewID())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp) // 没挪成也别把临时文件留在正文目录里
		return err
	}
	return nil
}

// readNoteFile 读一篇 .md 的原文。
func readNoteFile(root, rel string) (string, error) {
	raw, err := os.ReadFile(absUnder(root, rel))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
