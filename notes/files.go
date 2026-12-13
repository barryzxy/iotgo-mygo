package notes

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// 磁盘这一档的形状都在这个文件：库根下的目录布局、一篇 .md 该叫什么、写出去与读回来
// 怎么互为逆运算、原子替换与跨进程锁、回收站，以及图片附件的落盘。
//
// 为什么单独开一个文件而不是塞进 store.go：那边讲的是「一次保存的合并顺序」，是库的
// 语义；这边全是路径算术与 os 调用，读的人得先知道磁盘长什么样才能读懂那边的先写文件
// 后写索引为什么是对的。

const (
	// IndexName 是库根的索引文件名：只存形状（版本、文件夹、笔记挂接），不存正文。
	IndexName = "library.json"
	// NotesDirName 是正文目录的段名，也是 External 的第一段（checkExternalPath 认它）。
	NotesDirName = "notes"
	// TrashDirName 收应用内删除的 .md 与其附件夹：文件是用户的，删除只断引用，
	// 而移出去而不是留在 notes/ 是为了孤儿扫描不会把它再捡回来。
	TrashDirName = ".trash"
	// lockName 是跨进程写锁。点开头：它在 notes/ 外面（库根），不会碍着用户看自己的文件。
	lockName = ".lock"
	// recoveryPrefix 是冲突恢复副本的名字前缀。点在开头有两个理由：孤儿扫描跳过
	// notes/ 里点开头的文件（恢复副本不该变成新的一篇），以及它在文件管理器里
	// 排在正经笔记后面，不会混进「我写过的东西」。
	recoveryPrefix = ".recovery-"
	// AssetsSuffix 是一篇附件夹跟在文件基名后面的那一段：foo.md → foo_assets/。
	AssetsSuffix = "_assets"
	// LegacyAssetsSuffix 是更早一版 liubai 同款（foo.assets/）；仍认、仍跟着改名/回收。
	LegacyAssetsSuffix = ".assets"
	// SharedAssetsDirName 是短暂用过的同层共享夹名（assets/）；扫描跳过，搬家时按引用拷。
	SharedAssetsDirName = "assets"
	// DraftsDirName 收「上次没存下来的那一版正文」。它在库根不在 notes/，而且点开头的
	// 目录孤儿扫描根本不钻（见 skipScanDir），所以草稿不会被误收成一整篇新笔记。
	DraftsDirName = ".drafts"

	// lockTimeout 是拿写锁愿意等的上限。等不到就照旧合并写回：两边的 Save 都是
	// 「重读 → 按 ID 合并 → 整块写」，撞车的后果最多是同一篇以最后一笔为准，
	// 而把人挡住两秒以上说不了话才真的不能接受。
	lockTimeout = 2 * time.Second
	// lockStale 是被认定遗骸的时限：进程崩在半路留下的锁不该让下一本笔记永远写不进去。
	lockStale = 30 * time.Second

	// TrashRetention 是 .trash/ 里那份副本留多久（与 liubai 同为 30 天）。留短了是删
	// 人的稿，留长了回收站会变成第二个正文目录——几百篇之后没人分得清哪一份是要看的。
	TrashRetention = 30 * 24 * time.Hour
)

// MaxImageBytes 是单张图片的上限（照 liubai 的 20MB）。量的是原始字节：解码之后才
// 拦不住的是内存，而这里要的只是「别把一个人的附件夹撑到几百兆」。
const MaxImageBytes = 20 << 20

const (
	// minImageSide 挡的是 1x1 追踪像素与图标碎片那一类垃圾：粘贴板里偶尔有，
	// 落进笔记只会剩下一个点开不了的引用。
	minImageSide = 10
	// maxImageSide 与 liubai 同数：超过它的图先是被预览夹扁，然后是解码占掉整块内存。
	maxImageSide = 16000
)

// ErrNoRoot 是没有库根时的写请求。它不是错误场景：纯算式单测与没解析出目录的环境
// 都走这一条，UI 那边把它与 ErrNoStore 一样静默（notes_state.go）。
var ErrNoRoot = errors.New("notes: library root is not set")

// ErrBadImage 是这段字节不是我们收的图（png/jpeg/gif/webp 之外，或头都不对）。
// 判格式认的是魔数而不是扩展名：人从微信另存为能造出叫 .jpg 的 webp。
var ErrBadImage = errors.New("notes: unsupported image data")

// ErrImageSize 是尺寸越界：太小是垃圾，太大解码先出事。
var ErrImageSize = errors.New("notes: image dimensions out of bounds")

// ErrReadOnly 是那一篇（或它那一段附件）在盘上是只读的，我们一个字都没写进去。
// 单独一个错误而不是复用写盘失败：两者要对人说的话不一样——「磁盘满了」与「你自己
// 把这篇勾上了只读」的下一步动作完全不同，而后者根本不该让人再试一次。
var ErrReadOnly = errors.New("notes: file is read-only on disk")

// idSuffix 取 ID 前 8 个字符当文件名的稳定尾巴。
//
// 尾巴必须定长且只含十六进制字符，因为 titleFromName 认的就是「最后一个横杠后面正好
// 是 8 位十六进制」——那一条是「没有 H1 的一篇要从文件名倒推标题」唯一的凭据。旧库迁
// 进来或手改过的 ID 什么形状都有（`zz` 这种一个十六进制字符都没有），所以不合规就整段
// 退回 ID 的哈希尾巴：反正这个短后缀只负责「同题的两篇不撞车」与「能被砍回标题」。
func idSuffix(id string) string {
	if len(id) >= 8 && isHexish(id[:8]) {
		return id[:8]
	}
	return shortHash(id)[:8]
}

// NoteFileName 是一篇该占的文件名：洗过的标题 + ID 的短后缀 + .md。后缀让「两个同名
// 标题的两篇」天然不撞，改标题只是重命名，不需要扫描目录去补 " (2)"——那套去重只在
// 导出给人家的目录里用（export.go），自家库里带后缀更明白。
func NoteFileName(title, id string) string {
	return exportBase(title) + "-" + idSuffix(id) + ".md"
}

// Layout 是一篇正文站在 notes/ 下面该占的那两段：app 分区与虚拟目录链。
//
// 为什么两段一起传、而不是各加一个参数：磁盘路径必须只有一个派生入口。一旦
// 「app 段」与「目录链」在两处各拼各的，改标题的重命名、附件夹、孤儿扫描就会算出
// 三个互不相同的路径，而任何一个错了都只表现为「图片不见了」「这篇又成了孤儿」。
// 零值 Layout 就是老形状（notes/ 顶层），所以没解析出 app 名的环境与纯算式单测
// 不必跟着改。
type Layout struct {
	// App 是本 app 的分区段（iotgo-modbus、tmai-iotgo）；空着就不落分区。
	App string
	// Folder 是左栏那几层的名字链（"服务器/机房"）；空着是根。
	Folder string
}

// segSafe 洗一段能当目录名的文字：与文件名同一套非法字符（exportBase），另外把
// 说不出一层目录的那几种收成空。
//
// 三种空都得挡：exportBase 会把空白标题洗成 "Untitled"，那一句是**界面上的占位**
// （库里存的仍是空串，见 UntitledLabel），让它进路径就等于凭空多出一层叫 Untitled
// 的目录。"." 与 ".." 更要挡——它们会让拼出来的路径走出库根，而 checkExternalPath
// 是最后一道闸，不该反过来指望它替我们把名字改对。
func segSafe(name string) string {
	if name == "." || name == ".." || strings.TrimSpace(name) == "" {
		return ""
	}
	return exportBase(name)
}

// DirRel 是这个布局在库根下的目录段（斜杠分隔，不含文件名）。洗不动的段直接丢：
// 一层凭空消失比整条路径作废好收拾——笔记还在盘上，只是站浅了一层。
func (l Layout) DirRel() string {
	out := NotesDirName
	if seg := segSafe(l.App); seg != "" {
		out += "/" + seg
	}
	for _, seg := range strings.Split(l.Folder, "/") {
		if clean := segSafe(seg); clean != "" {
			out += "/" + clean
		}
	}
	return out
}

// ExternalRel 是一篇在库根下的相对路径（斜杠分隔，索引里存的就是这个形状）。
func ExternalRel(l Layout, title, id string) string {
	return l.DirRel() + "/" + NoteFileName(title, id)
}

// AssetsDirRel 是一篇附件夹在库根下的相对路径。与 .md 同名平级（foo.md → foo_assets/），
// 改标题时夹跟着改名，正文里的引用前缀一并换（见 rewriteAssetRefs）。
func AssetsDirRel(l Layout, title, id string) string {
	return l.DirRel() + "/" + assetsBase(NoteFileName(title, id))
}

// assetsBase 是附件夹的基名：与 .md 同名去尾再加 AssetsSuffix。
func assetsBase(name string) string {
	return strings.TrimSuffix(name, ".md") + AssetsSuffix
}

// skipAssetDir 认 notes/ 下面不该当正文层钻的附件目录：*_assets、旧 *.assets、共享 assets/。
func skipAssetDir(name string) bool {
	return name == SharedAssetsDirName ||
		strings.HasSuffix(name, AssetsSuffix) ||
		strings.HasSuffix(name, LegacyAssetsSuffix)
}

// partitionOf 取一篇站在 notes/ 下面那个分区名。
//
// 优先级是「盘上已在的分区 → 来源标签 → 当前 app」，把盘上那一条排在最前是有原因的：
// 一本共享库里躺着好几个 app 各自写下的篇，如果按「现在打开着的是哪个 app」算，用
// 另一个 app 开一次就会把它们全搬进自己的分区，来回开两次就成了乒乓搬家。
//
// 盘上那一段算不算分区，看的是它是不是目录链的第一层（chainHead）：左栏目录也会落成
// notes/ 下面第一层的真目录（"现场"），把它当分区，本 app 下一次保存就会在它们外面
// 再套一层自己的名，而路径一变就要重命名 .md、搬附件夹、改写正文里的每一句图片引用。
// 比名字而不是比层数：链的深度在盘上未必对得上——还没搬家的一篇，盘上比索引浅一层；
// 刚在左栏加了一层的一篇，盘上又比索引浅一层。只有「这一段是不是链上第一层的名字」
// 能把它认出来；认不出就按没有分区处理，交给标签与当前 app，下一次保存自然会搬正。
//
// 认不出分区也不代表路径里没有分区段：有来源标签的按标签落，没标签的按当前 app 落——
// 老库那些还躺在 notes/ 顶层的 .md 就是靠这一条在第一次保存时搬进分区的。
func partitionOf(external, chain, tagged, current string) string {
	if rest, under := strings.CutPrefix(external, NotesDirName+"/"); under {
		// 没有斜杠就是 notes/ 顶层那一支老形状，说不上分区。
		if seg, _, deeper := strings.Cut(rest, "/"); deeper {
			if seg = segSafe(seg); seg != "" && seg != chainHead(chain) {
				return seg
			}
		}
	}
	if tagged != "" {
		return tagged
	}
	return current
}

// DiskPartitions 数 notes/ 下面此刻真存在的第一层目录，给摊树当分区名单的补充
// （TreeOptions.Parts）：这一档要说的是「notes/ 下面有哪几层」，光从库里的篇倒推
// 会漏掉盘上刚建好、一篇还没落进去的那一层——人从文件管理器里看得见的东西，树上
// 不该装看不见。
//
// 只认「洗不动」的名字（segSafe 原样往返）：分区名两头都走 segSafe（写出去是
// Layout.DirRel，读回来是 partitionOf），名字带非法字符的目录是外来手笔，两头都
// 对不上号，画进树里只会多出一档永远挂不上篇的空位。点开头与附件夹照扫描那套跳过
// （skipScanDir）：那不是分区，是恢复副本与 *_assets / *.assets / assets/ 的地盘。
func DiskPartitions(root string) []string {
	if root == "" {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(root, NotesDirName))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || skipScanDir(e.Name()) {
			continue
		}
		if segSafe(e.Name()) != e.Name() {
			continue
		}
		out = append(out, e.Name())
	}
	slices.Sort(out)
	return out
}

// chainHead 是目录链的第一层名（洗成能当目录名的那一形）；空链给空串，意思是「根上
// 没有层，notes/ 下面第一段就只能是分区」。
func chainHead(chain string) string {
	head, _, _ := strings.Cut(chain, "/")
	return segSafe(head)
}

// LayoutOf 算一篇现在站在（以及下一步该站在）哪一段布局上。凡是派生路径的入口都从
// 这里走，包括 app 层要插图时问的那一句。
//
// Folder 取的是索引里的父链；父链成环时 FolderPath 会说 no，此时按根处理——半截
// 路径拼出来的目录比站浅一层更难收拾（它会造出一个盘上永远对不上索引的孤儿目录）。
func LayoutOf(lib Library, currentApp string, n Note) Layout {
	chain, ok := FolderPath(lib, n.Folder)
	if !ok {
		chain = ""
	}
	return Layout{App: partitionOf(n.External, chain, AppTagOf(n.Tags), currentApp), Folder: chain}
}
