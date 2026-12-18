// Package notebook 是一扇完整的笔记本窗口：树、正文编辑器、预览、双链、导出。
//
// 它从六支应用里的 internal/app 收上来。那边每一支都抄了同一份五千行界面，两两
// 只差三十到八十行——差的正是「@3 算不算一个从站」这类域内话，所以那几行留宿主，
// 其余上收。分层上属第 7 层（在 shell 之下、examples 之上）：开窗要 shell.NewWindow，
// 正文要 data 的表与 overlay 的弹层。公开面是 Book/Window 与它们的方法，不是一文件
// 一组件的 ui.Element 门面，故与 flow、packager、software 同例挂进 ours。
//
// 两条边界要守住。一、算式不在这里：库形状、合并、断链、导出快照全在 notes 包，
// 本包只管拿快照、把一次事件写成一次库操作、以及在闸门点上决定「存不进去就别做这一步」。
// 二、本包不认识任何一支配线：它要的文字、日志、旧库、设置、重绘、主题、窗口摆放，
// 一律由宿主经 Options 接进来；反过来宿主也不碰 Book 的字段，只调它的方法。
package notebook

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Level 是日志那一档的名字。本包不挑日志库：宿主把它那套（devlog、zap、slog）
// 接成一个函数就行。为什么不用 fmt 那种 printf——笔记里的每一条日志都带结构化字段
// （哪几支文件、几个冲突），摊成一句字符串就查不回现场了。
type Level uint8

const (
	LogDebug Level = iota
	LogInfo
	LogWarn
)

// KV 是旧库迁移要的那一小块键值盘。新写的笔记一律进 notes.Store 那个目录，只有
// 「本 app 以前把整本库存成一个 JSON blob」这一件事还需要它（见 Book.adoptLegacy）。
type KV interface {
	Get(key string) (raw []byte, found bool, err error)
	Put(key string, payload []byte) error
}

// 迁移源与一次性 flag 那三把键。字符串是数据格式的一部分，不是界面串：老版本写进去的
// 就是这三条，换了名字等于把人家写过的东西判成没写过。
const (
	KeyLegacyLibrary = "note_library"
	KeyGlobalNote    = "global_note"
	KeySeededRelease = "note.seeded.release"
)

// RefHooks 是域内链接那四站。本包认得 [[双链]]、http、图片路径，至于「@3 是不是一个
// 从站、`4x40001` 是不是一个地址」说的是线那头的事，只有宿主知道，所以留四个洞。
//
// 四站都可以留 nil：那样笔记就是一篇普通 markdown，双链、导出、树照常工作。
type RefHooks struct {
	// Resolve 接 markdown 的 Resolve：一个 @提及或 #引用，问它算不算一个可跳的去处。
	// 递进来的 inline.Text 带着那个前导符号（"@3" 而不是 "3"），判词要自己剔。它每帧每个
	// token 都要被问一次，所以只能按字形判，不能按「现在有没有那一页」判
	// ——否则人新加一个面板就会让正文里那些段落重排一遍。
	Resolve func(inline parser.Inline) (string, bool)
	// CodeLink 接 markdown 的 CodeLink：`4x40001` 带着区号前缀才算地址，裸一串数字
	// 多半是某人记下的一个值，连成链接只会让一张读数表整排变成蓝字。
	CodeLink func(code string) (string, bool)
	// Open 是那一次点击：handled 表示这一串归这里管，本包不再往下试别的 scheme。
	// toast 是落点那一句，由本包画进这一扇窗口的提示条——宿主只负责怎么说，不负责它
	// 出现在哪一格（否则每支应用都得摸一遍窗口内部才能报出一句话）。空串就是不说。
	Open func(dest string) (handled bool, toast string)
	// Preview 是鼠标停在那种链接上时的小卡。返回 nil 表示这一串不归它管。
	Preview func(dest string) func(tip ui.Element)
}

// Options 是宿主接进来的那几样能力。一个 Options 配一本 Book；六支应用共用本包，
// 靠的就是这张表而不是往包里塞 if。
//
// 必填的是 Text/Textf/Dir/Redraw，其余留空都有意义的退路（不记日志、不管旧库、
// 没有域内链接）。为什么是函数表而不是接口：接口要宿主另起一个类型并把方法逐个
// 转发，而这里九项里有六项在宿主那边本来就是一个方法值，直接填进来最省事。
type Options struct {
	// App 是本应用的名字，写进笔记的来源标签（notes 包那一路 {@App:名@}）。
	// 共享库里看不出这句话是在哪里写下的，比没有这句话更麻烦，所以它必填。
	App string

	// Dir 是共享库那个目录。每次现问而不是 New 时读一次：宿主可能还没解析出数据
	// 目录（纯引擎单测里根本没建过窗口），那时 notes 包把空串读成「只在内存里算」。
	Dir func() string

	// Text/Textf 是文案。本包不自带词条表：宿主的 i18n 认得自己那些键，而新增一个
	// 英文键必须同步它的中文目录，那本账只能在宿主那边结。
	Text  func(string) string
	Textf func(string, ...any) string
	// Count/Ago 是「怎么把一个数、一段时间说成人话」。中文里五位数折成「1.2 万」、
	// 五分钟前不说成「300 秒前」，那本口径与词条表一样归宿主；没接就用最直的那一种写法。
	Count func(int) string
	Ago   func(t, now time.Time) string
	Log   func(level Level, msg string, kv ...any)
	KV    KV
	Refs  RefHooks
	// Host 是「现在说的是哪一台机器」：从台账某一行打开笔记本就给那一台，从菜单、托盘
	// 或顶栏那颗图标开就返回零值 HostRef。留空钩子等于这个 app 没有机器可认。
	//
	// 它只开一挡筛选，不改数据：认得出机器时左边那一列多出「全部笔记 / 这台机器」那一排
	// （按 host 标签筛，见 notes.HostKeep），认不出时那一排整块不画。为什么要问宿主而不是
	// 让本包记住当前窗口：笔记本只有一扇，而它是从哪一行叫出来的只有那边知道。
	//
	// 这个钩子每一帧都会现问，所以换了那台不必重建这一本；但要打一声 Book.HostChanged——
	// 左边那一列整个坐在 treeRev 上，不推那一格就还是旧那台的名字与旧那一棵行。
	Host func() notes.HostRef
	// SeedBody 是第一次绑定库时要种进去的那一篇「更新说明」的正文。各支应用要种的
	// 字不一样，所以正文留在宿主自己 embed；本包只管「种过没有」那一格 flag 与按正文
	// 哈希查重（库里已经有同一篇就不再种第二份）。留空就是不种。标题不给宿主挑：种的
	// 永远是同一件事，那一句话走 tr("Release Notes")，由宿主的词条表决定它怎么说。
	SeedBody string
	// EditorLineHeight 是正文那一格的行高倍数。留 0 就用内核默认的 1.5：正文
	// 是 13 DIP 等宽字，而各支侧栏标签与工具条文字自己的字号不一样，同一
	// 个倍数在两支里看上去并不相同。本包不替宿主决定这件事，只把口子留着；
	// 字号仍走 View.FontDelta（那是用户自己调的，不是宿主口径）。
	EditorLineHeight float32
	LoadView         func() (View, bool)
	SaveView         func(View) error
	Redraw           func()
	Bump             func()
	Theme            func() *ui.Theme
	Rev              *ui.Signal[int]
	Place            func(win *mygo.Window)
	Dock             func()
	HasMainWindow    func() bool
	WindowBG         func() string
}

// New 建一本笔记。Options 里那几个函数被复制进 Book，之后宿主改自己那份不影响已建的
// 这一本——宿主是在启动时填这张表的，填完就该忘了它。
func New(o Options) *Book {
	if o.Text == nil {
		o.Text = func(s string) string { return s }
	}
	if o.Textf == nil {
		o.Textf = func(f string, a ...any) string { return fmt.Sprintf(f, a...) }
	}
	if o.Dir == nil {
		o.Dir = func() string { return "" }
	}
	if o.Redraw == nil {
		o.Redraw = func() {}
	}
	b := &Book{o: o, noteDrafts: map[string]*noteDraft{}}
	// rev 是窗口那一整块内容所等的重装配代数。宿主必有一份（它自己的 redraw 推的就
	// 是这一格）；没传进来说明这一本没有外壳——纯引擎单测里也要能让 DynamicOn 摸到
	// 一个真的信号，所以自建一格并把 redraw 串成「先推自己，再问宿主」。
	b.rev = o.Rev
	if b.rev == nil {
		b.rev = ui.NewSignal(0)
		outer := o.Redraw
		b.o.Redraw = func() {
			b.rev.Set(b.rev.Peek() + 1)
			outer()
		}
	}
	b.treeRev = ui.NewSignal(0)
	return b
}

// ---------------------------------------------------------------- 契约的内部便道
//
// 这几句存在的理由：调用点散在两千行绘制里，每处都写 b.o.Text("...") 会把要说的
// 事淹没在管道里；而它们必须是方法而不是包级函数——包级的翻译入口等于全局状态，
// 两扇窗口、两份词条表就串了。

func (b *Book) tr(text string) string { return b.o.Text(text) }

func (b *Book) trf(format string, args ...any) string { return b.o.Textf(format, args...) }

// count 说一个数。没接就直写：底栏那一句「多少行多少字」宁可读起来平淡，也不能没有。
func (b *Book) count(n int) string {
	if b.o.Count == nil {
		return strconv.Itoa(n)
	}
	return b.o.Count(n)
}

// ago 说「多久之前」。没接就退回一个绝对时刻——说「未知」比按自己的口径猜一个「3 天前」
// 好：宿主那一份是跨年要换说法的，本包不知道那条规矩。
func (b *Book) ago(t, now time.Time) string {
	if b.o.Ago == nil {
		return t.Format("2006-01-02")
	}
	return b.o.Ago(t, now)
}

// log 说一句带字段的话。kv 是成对的「键、值」，落单的那一个当纯文本丢掉：调用点
// 在错误分支上，值可能来自一个为空的字段，宁可少一条日志也不要在那里 panic。
func (b *Book) log(level Level, msg string, kv ...any) {
	if b.o.Log == nil {
		return
	}
	if len(kv)%2 != 0 {
		kv = kv[:len(kv)-1]
	}
	b.o.Log(level, msg, kv...)
}

// noteDir 是共享库目录。没接（纯单测）就是空串，notes 包那一路自然退化成内存。
func (b *Book) noteDir() string { return b.o.Dir() }

// host 问这一本此刻说的是哪台机器。没接钩子就是零值 HostRef——Known 为假，于是「这台
// 机器」那一排不露面、范围筛选也就是 nil，与本包没有这一挡时一字不差。
func (b *Book) host() notes.HostRef {
	if b.o.Host == nil {
		return notes.HostRef{}
	}
	return b.o.Host()
}

// draftsDirOf 是那一批未存草稿的目录。notes 包拼的是同一个路径，这里再拼一遍
// 只是为了把「写不进去」那句话里的目录名说清楚。
func (b *Book) draftsDirOf(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, notes.DraftsDirName)
}

// kvGet / kvPut 是旧库那一条键值盘的两端。没接 KV 就是本 app 从来没有过一个内联的
// 旧库（新版应用直接写共享目录），那么「读不回、found=false」就是正确的回答，不必
// 让四个调用点各自判一次 nil。
func (b *Book) kvGet(key string) (raw []byte, found bool, err error) {
	if b.o.KV == nil {
		return nil, false, nil
	}
	return b.o.KV.Get(key)
}

func (b *Book) kvPut(key string, payload []byte) error {
	if b.o.KV == nil {
		return nil
	}
	return b.o.KV.Put(key, payload)
}
