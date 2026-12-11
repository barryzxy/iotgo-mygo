package notes

import (
	"slices"
	"strings"
)

// Row 是树里的一行：文件夹与笔记摊平成同一种形状，资料库页与左栏面板因此走同一
// 份算法而不是各排一次。照 motty 的 noteTreeEntry 那四格，外加一个 Pinned——钉住
// 的行要在标题前面多说一句，靠 ID 回库里查太绕。
type Row struct {
	ID     string
	Label  string
	Folder bool
	Pinned bool
	Depth  int
	// Key 是这一行在树上的身份。不开分区那一档时它就是 ID；开了以后同一层目录会在
	// 几个分区下各显一份（盘上就是几个真目录），光靠库 ID 撞在一处，树那边要的是一个
	// 键一行，所以摊树时把分区一并编进去（见 RowKey）。settings 里那份展开名单存的
	// 也是这个键。
	Key string
	// Partition 是这一行站在 notes/ 下面那一段分区名，取的就是磁盘上那一段（LayoutOf：
	// 盘上已在的分区 → 来源标签 → 当前 app），不是来源标签本身——两者不一致时磁盘说
	// 了算，否则树会说「这篇在 iotgo-modsim 里」而文件管理器里它在另一支。空是没开
	// 分区那一档。分区那一行自己的 ID 是空、Partition 是它的名。
	Partition string
	// Kids 说这一行下面此刻真有没有东西（同一个分区里）。没展开的文件夹这一帧不带子
	// 行上来，画的那一头只能靠这一句决定给不给一枚箭头——按库里的事实猜会把「有」判
	// 成「没有」，那一层从此开不了。
	Kids bool
	// Source 是这一篇来路的那个 app 名（{@App:...} 标签解出来的），空是认不出。
	// 摊树时就带出来，画的那一头才不用为每一行回库里扫一遍 tags。
	Source string
	// Updated 是那一篇最后一次落盘的时间戳原样（UTC RFC3339Nano），空是没写过时间。
	// 带原样而不是带 time.Time：摊一次树要过几百行，而多数行根本不上屏——解析交给画的
	// 那一头按需做（ParseStamp）。老库里那几篇没有这一串的，读回来就是空，UI 那一边
	// 认「空 = 不说时间」，而不是拿「1年1月1日」糊上去。
	Updated string
}

// IsPartition 说这一行是不是分区那一档本身。认「有分区名而没有库 ID」而不是某个标记
// 字段：分区那一层在库里根本不存在（它是磁盘上的一层目录，不是人建的一层），硬要给它
// 编一个 Folder 记录，改名与删层就会去动一个并不存在的东西。
func (r Row) IsPartition() bool { return r.ID == "" && r.Partition != "" }

// PartitionKey 是分区那一行在树上的身份。@ 开头：库里的 ID 是十六进制串（NewID），
// 目录与笔记的键要么就是那样的 ID、要么是「分区/」那样的两段，都撞不上这一形。展开
// 名单里存的也是它——分区那一档塌不塌，问的就是这一串在不在名单上。
func PartitionKey(app string) string { return "@" + app }

// TreeOptions 是排一次树要用的全部输入。Draft 是「拿草稿里的现值算」那一挡：搜索
// 与标题都得看见没落盘的那几行，不然人一边打搜索框一边看不见自己刚写的字（motty
// 靠 browse 钩子做同一件事）。
type TreeOptions struct {
	Expanded map[string]bool
	Query    string
	// App 是本 app 的名。给了它才在最上面开一档分区（notes/ 下面那几层真目录，见
	// LayoutOf）：共享库里好几个 app 各写各的，光看索引里那一棵分不出「现场」是两个
	// 分区里各有一份。空着就是老形状——整棵一层分区都不画，导出与别的调用方不受影响。
	// 展开名单在这一档里存的是 Row.Key，不是库 ID。
	App string
	// Parts 是盘上 notes/ 下面已有第一层目录的名单（DiskPartitions 扫出来的，调用方
	// 读盘时缓存，别放进绘制那一趟）。分区这一档认的是磁盘事实，光从库里的篇倒推会
	// 漏掉刚建好还空着的那一层。只在开了分区那一档、且没有搜索串时并进来：搜索态里
	// 那一档挂不上任何命中，画出来只是一行没人要的空白。
	Parts []string
	// Keep 是范围筛选（「只看这台机器」），nil 是全都要。它不看 Query，两者各管一头。
	Keep func(Note) bool
	// Draft 返回一篇在编辑器里的那一份；没有草稿时 ok 为 false。
	Draft func(id string) (title, body string, tags []string, ok bool)
}

// treeScan 是一次摊树要用的全部索引：按层排开、每一层排好序，并且已经把范围
// 筛选与查询筛掉了不该上屏的行。摊树与搜索共用它一份，否则同一串关键字会给出
// 两个答案。
type treeScan struct {
	query   string
	app     string
	folders map[string][]Folder
	notes   map[string][]Note
	parent  map[string]string
	// part 是一篇站在哪个分区（note ID → 分区名），只在开了分区那一档时填。
	part map[string]string
	// disk 是盘上 notes/ 下面已有的第一层目录（opts.Parts 原样），rootFold 是库里
	// 根上那几层目录的洗后名。前者给分区名单补空档，后者挡的就是那些「其实是左栏
	// 目录」的第一层：notes/现场/ 在盘上与分区长得一样，可它在树里归本 app 那一档
	// 下面管，再开一档 @现场 就成了一个目录两行。
	disk     []string
	rootFold map[string]bool
	// own 是这一层直接挂着的篇按分区数的数，subPart 是整支子树里出现过的分区，
	// subNote 说这一支子树里有没有任何一篇。三笔账自底向上算一次，摊树时那一层
	// 该不该在这个分区里露面、有没有孩子，就都只查表不再递归。
	own     map[string]map[string]int
	subPart map[string]map[string]int
	subNote map[string]bool
}

func scanTree(l Library, opts TreeOptions) *treeScan {
	s := &treeScan{
		query:   strings.ToLower(strings.TrimSpace(opts.Query)),
		app:     strings.TrimSpace(opts.App),
		folders: map[string][]Folder{},
		notes:   map[string][]Note{},
		parent:  map[string]string{},
		part:    map[string]string{},
		own:     map[string]map[string]int{},
		subPart: map[string]map[string]int{},
		subNote: map[string]bool{},
	}
	for _, f := range l.Folders {
		s.parent[f.ID] = f.Parent
		s.folders[f.Parent] = append(s.folders[f.Parent], f)
	}
	for _, n := range l.Notes {
		if opts.Keep != nil && !opts.Keep(n) {
			continue
		}
		if s.query != "" && !noteMatches(n, opts, s.query) {
			continue
		}
		s.notes[n.Folder] = append(s.notes[n.Folder], n)
	}
	if s.query != "" {
		// 命中一篇要把整条父链留下（不带上就看不见自己搜到的东西在哪一层），
		// 命中一个文件夹名则只留下它自己与它的父链，而不是把它的全部内容一起放出来。
		visible := map[string]bool{}
		raise := func(from string) {
			for cur, guard := from, 0; cur != "" && guard <= len(l.Folders); cur = s.parent[cur] {
				if visible[cur] {
					break
				}
				visible[cur] = true
				guard++
			}
		}
		for folder := range s.notes {
			raise(folder)
		}
		for _, f := range l.Folders {
			if strings.Contains(strings.ToLower(f.Name), s.query) {
				visible[f.ID] = true
				raise(f.Parent)
			}
		}
		for parent, fs := range s.folders {
			kept := make([]Folder, 0, len(fs))
			for _, f := range fs {
				if visible[f.ID] {
					kept = append(kept, f)
				}
			}
			s.folders[parent] = kept
		}
	}
	for _, fs := range s.folders {
		// 层内排序必须是全确定的，否则同一份库在两个窗口里会排出两个样子，
		// 下一次拖放的重排就会落在错的落点上。排的是 map 里那一片，不用写回。
		slices.SortFunc(fs, func(a, b Folder) int {
			if a.Order != b.Order {
				return a.Order - b.Order
			}
			if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
				return c
			}
			return strings.Compare(a.ID, b.ID)
		})
	}
	for _, ns := range s.notes {
		slices.SortFunc(ns, func(a, b Note) int {
			if a.Pinned != b.Pinned {
				if a.Pinned {
					return -1
				}
				return 1
			}
			if a.Order != b.Order {
				return a.Order - b.Order
			}
			if c := strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)); c != 0 {
				return c
			}
			return strings.Compare(a.ID, b.ID)
		})
	}
	s.planPartitions(l)
	if s.app != "" && s.query == "" {
		// 盘上的空档只在没有搜索串时补进来：搜索态里分区名单本来就只数命中那几篇
		// （见 partitions），挂不上命中的空档这时只是噪音。
		s.disk = opts.Parts
		s.rootFold = map[string]bool{}
		for _, f := range l.Folders {
			if f.Parent == "" {
				s.rootFold[segSafe(f.Name)] = true
			}
		}
	}
	return s
}
