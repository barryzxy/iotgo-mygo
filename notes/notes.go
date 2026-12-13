// Package notes 是笔记本的真本与算式：库的形状、读写时的合并、那棵摊平的树、搜索
// 匹配、主机与主机组的标签编解码、两条一次性迁移。
//
// 算术与业务一律离开 UI 在这一层做完、在这里测到底（本仓硬规矩）：绘制只拿快照、
// 把一次输入写成一次库操作（见 notebook 包）。形状取自 motty，存储按本仓改过：库是
// 各 app 共享的一目录文件——正文的唯一真本是 notes/ 下的 .md，library.json 只存索引
// （按 ID 合并写回兜并发，见 store_merge.go）。
//
// 这个包只依赖标准库（外加 golang.org/x/image 的 webp 解码）：磁盘上那份库是所有宿主
// 共用的，多带一个依赖就多一处「宿主装不上就读不了别人的笔记」的风险，所以宁可用
// 标准库重写一遍。标签里的主机身份（tags.go）也只存字符串，不认识任何协议。
package notes

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"
)

const (
	// Version 是库的结构版本，也是两条一次性迁移的闸门：只有读回 0（没有记录，或旧版
	// 数据里没有这个字段）才去碰 global_note 与 profile.Notes，非 0 就再也不碰。
	Version = 1

	// MaxNotePayload 是单篇正文的上限。额度从「KV 单条记录包装后的字节」改成「单个
	// .md 文件的正文字节」：库在磁盘以后没有记录包装这一说了，正文才是分量，而 4MB
	// 对笔记场景已经大到没人能写满（liubai 给整篇文稿切的是 8MB）。
	MaxNotePayload = 4 << 20
)

// ErrTooLarge 是某一篇超出额度。UI 要单独拿它说一句「这篇太大了」，而不是把任何
// 一次写失败都说成同一句库坏了。
var ErrTooLarge = errors.New("notes: payload over limit")

// Folder 是树里的一个文件夹。Parent 为空是根；Order 是同层兄弟序号，不是时间戳。
type Folder struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Parent string `json:"parent,omitempty"`
	Order  int    `json:"order"`
}

// Note 是一篇笔记。Revision 是「这一版正文的身份」：正文一变就重发一个随机号（见
// SetBody），空着才算 sha256(Body) 兼容旧数据。Tags 里普通标签与主机/主机组、来源 app
// 那几类结构串混着放，解析靠前缀分流（tags.go）。
//
// External 与 Baseline 是磁盘那一档的正式字段：.md 相对库根的路径，以及两边最后一次
// 一致时的 sha256。正文的唯一真本是那个文件：索引里 Body 落盘前会被剥掉（omitempty），
// 内存快照里它始终带着从文件读回的那一份（store.go）。
//
// Origin 是「打开本地文件夹且选择不复制」时记下的绝对路径：正文读写走 Origin，
// External 保持为空，persist/orphan 逻辑不会把原文件搬进 notes/ 或改名。
type Note struct {
	ID       string   `json:"id"`
	Revision string   `json:"revision,omitempty"`
	Title    string   `json:"title"`
	Body     string   `json:"body,omitempty"`
	Folder   string   `json:"folder,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Pinned   bool     `json:"pinned,omitempty"`
	Order    int      `json:"order"`
	Created  string   `json:"created,omitempty"`
	Updated  string   `json:"updated,omitempty"`
	External string   `json:"external,omitempty"`
	Origin   string   `json:"origin,omitempty"`
	Baseline string   `json:"baseline,omitempty"`
}

// Library 是共享目录里 library.json 那一份索引的全部内容（正文在 notes/ 的 .md 里）。
type Library struct {
	Version int      `json:"version"`
	Folders []Folder `json:"folders,omitempty"`
	Notes   []Note   `json:"notes,omitempty"`
}

// NewID 是 16 字节十六进制，与 sshdev.newID 同形。为什么不在那边开一个口子过来用：
// 为一个私有函数跨包开口子不值，而随机数失败时的退路（拿时刻的哈希）两边必须一致，
// 抄一份反而更明白。
func NewID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return shortHash(time.Now().String())[:32]
	}
	return hex.EncodeToString(buf)
}

// shortHash 是任何一处需要「同一输入同一串」的地方唯一的算法来源：baseline 比对、
// Revision 的兜底、冲突分叉都从这里出，两边算法不一致就会有一次谁也说不清的假冲突。
func shortHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// Hash 是外部能用的那一层文本指纹（磁盘比对与 baseline 都拿它）。
func Hash(text string) string { return shortHash(text) }

// RevisionOf 取一篇的版本号。为什么允许为空：旧记录没有这个字段，正文哈希是同一版
// 内容的稳定指纹，够用来判断「这篇有没有被改过」，只是不能当版本身份去追血缘。
func RevisionOf(n Note) string {
	if n.Revision != "" {
		return n.Revision
	}
	return shortHash(n.Body)
}

// stamp 是时间戳唯一的写法：UTC 加 RFC3339Nano，比较与排序都按字典序成立。留本地
// 时区的话，换一台机器读同一份库就会看见「未来的笔记」。
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// ParseStamp 把 stamp 写回的串读回来；读不回就返回零值，让调用方按「没有时间」处理，
// 而不是拿一个墙上的现在冒充过去。
func ParseStamp(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, errors.New("notes: empty timestamp")
	}
	return time.Parse(time.RFC3339Nano, text)
}

// Clone Deep 一份库。写操作的入口都要它：UI 拿着的快照与即将写出去的那一份必须
// 不是同一块底层数组，否则「先改再校验」会把屏幕上的数据改坏了才被发现不合法。
func (l Library) Clone() Library {
	out := Library{Version: l.Version}
	if l.Folders != nil {
		out.Folders = append([]Folder(nil), l.Folders...)
	}
	if l.Notes != nil {
		out.Notes = append([]Note(nil), l.Notes...)
		for i := range out.Notes {
			out.Notes[i].Tags = append([]string(nil), l.Notes[i].Tags...)
		}
	}
	return out
}

// NoteByID 按 ID 找一篇；找不到是常态（它刚在另一个窗口里被删掉），不报错。
func (l Library) NoteByID(id string) (Note, bool) {
	for _, n := range l.Notes {
		if n.ID == id {
			return n, true
		}
	}
	return Note{}, false
}

// FolderByID 同上，找文件夹。
func (l Library) FolderByID(id string) (Folder, bool) {
	for _, f := range l.Folders {
		if f.ID == id {
			return f, true
		}
	}
	return Folder{}, false
}

// nextOrder 是同一层里下一个序号：取兄弟最大加一。为什么不用 len(全表)：删过几篇
// 之后 len 会与既有序号撞车，而撞了号的排序在屏幕上就是「新笔记插在中间」。
func nextOrder[T any](items []T, folder func(T) string, order func(T) int, parent string) int {
	highest := -1
	for _, one := range items {
		if folder(one) != parent {
			continue
		}
		if o := order(one); o > highest {
			highest = o
		}
	}
	return highest + 1
}

// NewNote 往库里加一篇空白笔记，返回新库与那一篇。发号顺序照 motty：先给 ID，再给
// 一个独立的 Revision——把两者写成同一个值，等于宣称「这一版内容就是这个随机串」，
// 以后想按版本追血缘就追不动了。
func NewNote(l Library, folder string, now time.Time) (Library, Note) {
	out := l.Clone()
	if out.Version == 0 {
		out.Version = Version
	}
	one := Note{
		ID:       NewID(),
		Revision: NewID(),
		Folder:   folder,
		Order:    nextOrder(out.Notes, noteFolder, noteOrder, folder),
		Created:  stamp(now),
		Updated:  stamp(now),
	}
	out.Notes = append(out.Notes, one)
	return out, one
}

// NewFolder 往库里加一个文件夹。名字为空照样加：重命名是紧跟着的一步，而在新建
// 那一刻拒绝空名字会让人以为按钮坏了。
func NewFolder(l Library, parent, name string, now time.Time) (Library, Folder) {
	out := l.Clone()
	if out.Version == 0 {
		out.Version = Version
	}
	one := Folder{
		ID:     NewID(),
		Name:   name,
		Parent: parent,
		Order:  nextOrder(out.Folders, folderParent, folderOrder, parent),
	}
	out.Folders = append(out.Folders, one)
	return out, one
}

// noteFolder / noteOrder 是给 nextOrder 与排序用的一对取数器；写成包级函数而不是
// 方法，省得泛型参数在调用点重复出现。
func noteFolder(n Note) string     { return n.Folder }
func noteOrder(n Note) int         { return n.Order }
func folderParent(f Folder) string { return f.Parent }
func folderOrder(f Folder) int     { return f.Order }

// RenameFolder 改一个文件夹的名字。空名字当作删除来看由调用方决定，这里只保证
// 「改完还是合法的一棵树」。
func RenameFolder(l Library, id, name string) Library {
	out := l.Clone()
	for i := range out.Folders {
		if out.Folders[i].ID == id {
			out.Folders[i].Name = name
		}
	}
	return out
}

// SetBody 换正文，并按 motty 的规矩重发版本号：正文一变就是一个新的 Revision。
// 只改标题或标签不走这里，因为那两个字段不参与「这一版正文是哪一版」的判断。
func SetBody(l Library, id, body string, now time.Time) Library {
	out := l.Clone()
	for i := range out.Notes {
		n := &out.Notes[i]
		if n.ID != id || n.Body == body {
			continue
		}
		n.Body = body
		n.Revision = NewID()
		n.Updated = stamp(now)
	}
	return out
}

// SetTitle 换标题。
func SetTitle(l Library, id, title string, now time.Time) Library {
	out := l.Clone()
	for i := range out.Notes {
		n := &out.Notes[i]
		if n.ID != id || n.Title == title {
			continue
		}
		n.Title = title
		n.Updated = stamp(now)
	}
	return out
}

// SetTags 换标签，并把结构串与普通标签按前缀分流后去重（NormalizeTags）。为什么
// 在写入点做而不是在读取点：库里只该有规范形，否则每一次比对都要重算一遍，还会
// 因为「两个窗口各自算」写出两份不同顺序的同一组标签。
func SetTags(l Library, id string, tags []string, now time.Time) Library {
	out := l.Clone()
	for i := range out.Notes {
		n := &out.Notes[i]
		if n.ID != id {
			continue
		}
		next := NormalizeTags(tags)
		if slices.Equal(n.Tags, next) {
			continue
		}
		n.Tags = next
		n.Updated = stamp(now)
	}
	return out
}

// SetAppSource 给一篇写上来源标签。已经有来源的一句都不改：编辑别人的笔记不把自己
// 写成它的来路——那一句只在「新建」那一路有用（noteNew、迁移、补种更新说明）。
func SetAppSource(l Library, id, app string, now time.Time) Library {
	if app == "" {
		return l
	}
	out := l.Clone()
	for i := range out.Notes {
		n := &out.Notes[i]
		if n.ID != id || HasAppTag(n.Tags) {
			continue
		}
		n.Tags = NormalizeTags(append(append([]string(nil), n.Tags...), EncodeAppTag(app)))
		n.Updated = stamp(now)
	}
	return out
}

// SetPinned 钉住或取下。钉住不动 Order：那个序号是同层里的位置，为了一个筛选标志
// 去重排全层，会把另一个窗口正在拖的那一步的落点说成别的。
func SetPinned(l Library, id string, pinned bool) Library {
	out := l.Clone()
	for i := range out.Notes {
		if out.Notes[i].ID == id {
			out.Notes[i].Pinned = pinned
		}
	}
	return out
}

// DeleteNotes 摘掉点名的那几篇，不动文件夹。换层与重排一律走 tree.go 的 MoveNote：
// 拖放与「拖进文件夹」是同一件事，开两个入口早晚会有一个不重排序号。
//
// 磁盘那一档不在这个函数里：它只算库的形状。把文件请出 notes/ 是 Save 那一步拿基准与
// 写出去的那一份对出来的（files.go 的 trashRemoved）——否则「删一篇」在回滚与失败重试
// 里会变成「文件已经没了而索引还指着它」。
func DeleteNotes(l Library, ids []string) Library {
	out := l.Clone()
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		drop[id] = true
	}
	kept := make([]Note, 0, len(out.Notes))
	for _, n := range out.Notes {
		if !drop[n.ID] {
			kept = append(kept, n)
		}
	}
	out.Notes = kept
	return out
}

// PayloadSize 是一篇正文的字节数。单独列出来，因为「超没超」这条红线得按落盘前的
// 真实长度算，而 UI 想在人还没松手之前就提示，只能调这一个函数。返回 error 是旧
// 签名的尾巴：按 marshal 算的那一版会失败，现在只量字符串，留着它是为了让调用方
// 不因为一个永远为 nil 的返回值去改一片 if。
func PayloadSize(n Note) (int, error) {
	return len(n.Body), nil
}

// HasHostLinked 报告库里有没有任何一篇挂着某台机器。它是「只看这台机器」那一挡该不该
// 露面的判据：挂接标签的那一半还没落地（目前只有迁移会把配置档上那一句旧笔记挂上机器），
// 所以绝大多数库里它都是 false——那一挡画出来就只会把人筛进一句空状态。
func HasHostLinked(l Library) bool {
	for _, n := range l.Notes {
		for _, tag := range n.Tags {
			if _, ok := ParseHostTag(tag); ok {
				return true
			}
		}
	}
	return false
}

// Validate 检查一个库能不能落盘：每一篇都在额度之内、笔记指的文件夹存在、文件夹的
// 父链存在且不成环、挂接的磁盘路径没有走出库根。
//
// 为什么整库一起查而不是只查改过的那一篇：合并写回会把另一个窗口那份并进来（store.go），
// 只有整库口径才能保证写出去的那一份一定读得回来；读不回来的库不是「这次没保存」，
// 是那本笔记再也打不开了。
func Validate(l Library) error {
	folders := make(map[string]Folder, len(l.Folders))
	for _, f := range l.Folders {
		if _, dup := folders[f.ID]; dup {
			return fmt.Errorf("notes: duplicate folder %q", f.ID)
		}
		folders[f.ID] = f
	}
	for _, n := range l.Notes {
		if n.ID == "" {
			return errors.New("notes: note without an id")
		}
		if n.Origin != "" {
			if !filepath.IsAbs(n.Origin) {
				return fmt.Errorf("notes: note %q origin must be absolute", n.ID)
			}
			if n.External != "" {
				return fmt.Errorf("notes: note %q cannot have both origin and external", n.ID)
			}
		} else if err := checkExternalPath(n.External); err != nil {
			return fmt.Errorf("notes: note %q: %w", n.ID, err)
		}
		if n.Folder != "" {
			if _, ok := folders[n.Folder]; !ok {
				return fmt.Errorf("notes: note %q points at missing folder %q", n.ID, n.Folder)
			}
		}
		size, err := PayloadSize(n)
		if err != nil {
			return err
		}
		if size > MaxNotePayload {
			return fmt.Errorf("%w: %d bytes over %d", ErrTooLarge, size, MaxNotePayload)
		}
	}
	// 父链逐层往上走，撞见自己走过的就是环。motty 在 validateNoteGraph 里对每一个
	// 文件夹都配一个独立的 seen：只查一次全局 visited 会把「两个各自合法、共享祖链」
	// 的分支误判成环。
	for _, f := range l.Folders {
		if f.Parent != "" {
			if _, ok := folders[f.Parent]; !ok {
				return fmt.Errorf("notes: folder %q points at missing parent %q", f.ID, f.Parent)
			}
		}
		seen := map[string]bool{f.ID: true}
		for cur := f.Parent; cur != ""; {
			if seen[cur] {
				return fmt.Errorf("notes: folder cycle through %q", cur)
			}
			seen[cur] = true
			next, ok := folders[cur]
			if !ok {
				break
			}
			cur = next.Parent
		}
	}
	return nil
}
