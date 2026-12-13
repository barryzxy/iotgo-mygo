package notes

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Store 是进程内那一份库快照，外加「共享库在哪一个目录」。
//
// 为什么必须有合并这一步而不是「写完更新快照、别人不追问」：本项目的多个连接窗口
// 共用一个进程、共用同一本目录里的那一份 library.json，一个窗口把整块索引重写一遍，
// 就会把另一个窗口刚写的那几篇抹掉。motty 用逐记录 CAS 防这件事（每篇一条 configstore
// 记录）；我们只有一份索引，所以 CAS 落在「按 ID 合并」这一层。
//
// 合并救不了的是同一篇在两个窗口里同时改：那只能最后一笔为准，写的时候也不会问。
// 这一条要说在前面，别让它成为一个「看起来有并发保护」的假象。
type Store struct {
	mu     sync.Mutex
	root   string // 共享库目录；空着就是「没有库」，与旧版没绑定 SQLite 同一语义
	app    string // 本 app 的名：正文按它分分区（files.go 的 Layout）；空着摊在 notes/ 顶层
	lib    Library
	raw    []byte // 上一次读到（或写出）的索引原始字节，合并的基准
	loaded bool
	events Events
	drafts map[string]DraftRecord // 这次启动读回来的未存正文，TakeDrafts 取走
}

// Events 是一次读写在磁盘那一侧的所见：UI 拿它决定说哪一句、往 devlog 记哪一条。
//
// 为什么把「发生了什么」摊成一个结构而不是打日志或返回一堆 error：这个包只依赖标准
// 库，两个分支的副本要逐字节对账（make push-notes），引用 internal/devlog 那种带分支
// import 路径的包会直接让那条对账作废；而「外部改过一篇」既不失败也不该崩，它是一条
// 需要被说出来的见闻。
type Events struct {
	Adopted   int      // 采纳了磁盘正文的篇数（外部编辑器或另一个 app 写的）
	Imported  int      // 从 notes/ 收编进来的孤儿 .md 篇数
	Conflicts int      // 两边都改过同一篇：按最后一笔写出，并留了恢复副本
	Pruned    int      // 回收站里过了保留期被清掉的条数（只在启动那一次 Load 里会非 0）
	Drafts    int      // 上次没存下来、这次读回来的草稿篇数
	ReadOnly  []string // 盘上只读、因此我们没写回去的那几支（库根下的相对路径）
	Missing   []string // 索引有记录、盘上没有正文文件的篇（ID）
	Skipped   []string // notes/ 里太大而没收进来的 .md（收进来会让整本库再也存不了）
	Stuck     []string // 该进回收站却没挪动的文件：留在 notes/，会被当孤儿再收一篇
}

// NewStore 给一个指向某个共享库目录的空壳。root 为空保持「没有库」那一条静默语义
// （纯算式单测、没解析出数据目录的环境都走它）。app 是本 app 的名，正文会落进
// notes/<app>/ 那一层分区；空着退回所有 .md 摊在 notes/ 顶层的老形状——但那是给
// 算式单测留的，真要存笔记的调用方都该把自己的名传进来。第一次用之前必须 Load：
// 一个没 Load 过的 Store 写出去会把库里已有的一切当成「我们删掉了」。
func NewStore(root, app string) *Store { return &Store{root: root, app: app} }

// Root 是共享库目录：报错文案与「打开所在文件夹」那一类都说它。
func (s *Store) Root() string { return s.root }

// App 是本 app 的名，也就是新建的正文将落进的那个分区。
func (s *Store) App() string { return s.app }

// NotesDir 是正文那一层（分区、目录链、.md 与 *_assets/ 都在它下面）。没有库根时给空
// 串，调用方那一步直接跳过而不是指向工作目录。
//
// 读某一篇的图不要用这一层，用 NoteDir：正文按「分区 + 目录链」落子目录以后，拿 notes/
// 当基目录，那句裸相对引用就一张图都对不上。
func (s *Store) NotesDir() string {
	if s.root == "" {
		return ""
	}
	return filepath.Join(s.root, NotesDirName)
}

// NoteDir 是那一篇正文所在目录的绝对路径——附件夹与它平级，正文里写的是相对它的裸路径，
// 所以预览读图（markdown.FileImages）的基目录必须是它，而不是 NotesDir。
//
// 还没落盘的一篇（索引里没有、或 External 还空着）退回 notes/ 那一层：那一篇本来也没有
// 盘上的图，给一个能用的目录比给空串好收拾——调用方要的是「挂得上就挂」。
func (s *Store) NoteDir(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.root == "" {
		return ""
	}
	top := filepath.Join(s.root, NotesDirName)
	n, ok := s.lib.NoteByID(id)
	if !ok {
		return top
	}
	if n.Origin != "" {
		return filepath.Dir(n.Origin)
	}
	if n.External == "" {
		return top
	}
	// External 本身就是从库根数起的（"notes/<分区>/<链>/x.md"），再拼一层 notes/ 就变成
	// notes/notes/，图永远找不到。
	return filepath.Dir(absUnder(s.root, n.External))
}

// TakeEvents 取走并清零上一次读写攒下的磁盘见闻。取走而不是读快照：一条「外部改过
// 两篇」的提示只该说一次，留在库里它会在下一次重画时又说一遍。
func (s *Store) TakeEvents() Events {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.events
	s.events = Events{}
	return out
}

// TakeDrafts 取走并清空这次启动读回来的草稿。与 TakeEvents 同一个语义：「有一版没存
// 下来的编辑」只该问人一次，接回或丢弃之后就再没人提它——留在库里会变成每次重画都
// 弹一条已经回答过的提示。
func (s *Store) TakeDrafts() map[string]DraftRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.drafts
	s.drafts = nil
	return out
}

// HasFile 报告一篇的正文文件在不在盘上。「文件缺失」那一行与警告条都问它：索引里
// 保留着这一篇（不自动删），所以只有盘上的现状能说明它到底还在不在。
func (s *Store) HasFile(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.lib.NoteByID(id)
	if !ok {
		return false
	}
	if n.Origin != "" {
		_, err := os.Stat(n.Origin)
		return err == nil
	}
	if n.External == "" {
		return false
	}
	_, err := os.Stat(absUnder(s.root, n.External))
	return err == nil
}

// Snapshot 是内存里那一份，不重读数据库。拿它之前要 Clone——直接改返回值会改到
// 快照本身，于是「基准」与「待写」成了同一个东西，合并就再也看不见差别。
func (s *Store) Snapshot() Library {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lib.Clone()
}

// ErrNoStore 是读不到库的结果：没有库根，或这个 Store 还没 Load 过。它不是错误场景：
// 纯引擎单测与没开过界面的测试都走这一条，所以 Save 也照它静默返回，而不是把一句
// 警告糊在屏幕上。
var ErrNoStore = errors.New("notes: library store is not available")
