package notes

import (
	"slices"
)

// planPartitions 算开分区那一档要用的三笔账：每篇站哪个分区、每层直接挂着的篇按
// 分区各有几篇、每层整支子树里出现过哪些分区。没给 opts.App 就整段不做——那一档
// 根本不开，算它是白算。
//
// 分区取 LayoutOf 而不是取来源标签：这一档要说的是「notes/ 下面有哪几层目录」，
// 磁盘那一段排第一（盘上已在的分区 → 标签 → 当前 app），拿标签画就会与文件管理器
// 里看见的对不上，而这一档存在的理由正是那个。
func (s *treeScan) planPartitions(l Library) {
	if s.app == "" {
		return
	}
	for _, n := range l.Notes {
		s.part[n.ID] = LayoutOf(l, s.app, n).App
	}
	for folder, ns := range s.notes {
		counts := s.own[folder]
		if counts == nil {
			counts = map[string]int{}
			s.own[folder] = counts
		}
		for _, n := range ns {
			counts[s.part[n.ID]]++
		}
	}
	// 自底向上并一次：递归而不是反复扫全表，是为了几百层的库也只走一遍。seen 挡的
	// 是成环的父链——那是坏数据唯一的来路，宁可这一支的账算浅一层，也不能在这里转不完。
	var acc func(id string, seen map[string]bool)
	acc = func(id string, seen map[string]bool) {
		if seen[id] {
			return
		}
		seen[id] = true
		parts := map[string]int{}
		for p, c := range s.own[id] {
			parts[p] += c
		}
		has := len(parts) > 0
		for _, child := range s.folders[id] {
			acc(child.ID, seen)
			for p, c := range s.subPart[child.ID] {
				parts[p] += c
			}
			has = has || s.subNote[child.ID]
		}
		s.subPart[id] = parts
		s.subNote[id] = has
	}
	for _, f := range l.Folders {
		acc(f.ID, map[string]bool{})
	}
}

// visibleIn 说 folder 那一层该不该站在 part 这一档里。两层判据：子树里有那一篇的
// 分区就露面；整支子树空着（一篇都没有）的层只站在本 app 那一档——那正是
// ensureFolderDirs 落它的那一支（每一层目录都在当前 app 的分区下面建一份），在别家
// 分区下面凭空画一层空的，只会让人以为那里也有一份。
func (s *treeScan) visibleIn(part, folder string) bool {
	if s.app == "" {
		return true
	}
	return s.subPart[folder][part] > 0 || (!s.subNote[folder] && part == s.app)
}

// hasIn 说 part 这一档里 folder 那一层下面真有没有东西（子目录或篇）。空的是根。
func (s *treeScan) hasIn(part, folder string) bool {
	if s.app == "" {
		return len(s.folders[folder]) > 0 || len(s.notes[folder]) > 0
	}
	if s.own[folder][part] > 0 {
		return true
	}
	for _, child := range s.folders[folder] {
		if s.visibleIn(part, child.ID) {
			return true
		}
	}
	return false
}

// partitions 是要开出来的那几档：本 app 永远排在最前（多数时候人要看的就是自己写的
// 那几篇），其余按名排。名单有两处来路：这一帧真得上屏的那些篇（s.notes 是筛过的，
// 被搜索挡掉的篇不该在树上留一档空的——那几篇的分区行本来就悬在命中上头），以及盘上
// notes/ 下面已有的第一层目录（opts.Parts，见 scanTree：空着的目录也露面，这一档说的
// 就是磁盘上有什么）。库里根上的那几层目录名不算分区——那是左栏目录落在盘上的样子，
// 它在树里是目录行，再来一档就成一个目录两行了。本 app 那一档则永远在场——刚建库、一篇
// 还没有时，那一档也得看得见，否则人不知道这一档存在过。
func (s *treeScan) partitions() []string {
	if s.app == "" {
		return []string{""}
	}
	seen := map[string]bool{s.app: true}
	var rest []string
	add := func(part string) {
		if part == "" || seen[part] {
			return
		}
		seen[part] = true
		rest = append(rest, part)
	}
	for _, ns := range s.notes {
		for _, n := range ns {
			add(s.part[n.ID])
		}
	}
	for _, part := range s.disk {
		if s.rootFold[part] {
			continue
		}
		add(part)
	}
	slices.Sort(rest)
	return append([]string{s.app}, rest...)
}

// RowKey 是一行的树身份，摊树与「谁在树上被点开」的两头都用它（展开名单里存的也就是
// 这个）。/ 分隔：库里的 ID 是十六进制串，分区名要么是本 app 的名、要么是盘上洗过的
// 那一段（segSafe），两者都不带斜杠，拼出来的键不会被误读成两层。分区是空串时键就是
// ID——没开分区那一档的老形状因此一个字节都没变。
func RowKey(part, id string) string {
	if part == "" {
		return id
	}
	return part + "/" + id
}

// noteMatches 拿草稿里的现值算一次命中：没落盘的那几行也必须搜得到，否则人一边
// 打搜索框一边看不见自己刚写的字（motty 靠 browse 钩子做同一件事）。
func noteMatches(n Note, opts TreeOptions, query string) bool {
	title, body, tags := n.Title, n.Body, n.Tags
	if opts.Draft != nil {
		if t, b, g, ok := opts.Draft(n.ID); ok {
			title, body, tags = t, b, g
		}
	}
	return Matches(query, title, body, tags)
}

// folderRow 与 noteRows 是一行的两种画法。文件夹只要自身（子树由 walk 接着钻），
// 笔记则要把草稿里的现标题顶上去：人正在打的那一句得先在他眼前那一行上出现。
//
// partitionRow 是分区那一行：它不在库里（只是 notes/ 下面的一层真目录），所以 ID 空着、
// 名字就是那一段目录名。树那边据此把它与真正的目录分开——改名、删层、往库里落一篇，
// 三样都不许作用在它身上。
func (s *treeScan) folderRow(part string, f Folder, depth int) Row {
	label := f.Name
	if label == "" {
		label = UntitledLabel
	}
	return Row{ID: f.ID, Key: RowKey(part, f.ID), Partition: part, Label: label,
		Folder: true, Depth: depth, Kids: s.hasIn(part, f.ID)}
}

func (s *treeScan) partitionRow(part string) Row {
	return Row{Key: PartitionKey(part), Partition: part, Label: part,
		Folder: true, Depth: 0, Kids: s.hasIn(part, "")}
}

func (s *treeScan) noteRows(part, folder string, depth int, opts TreeOptions) []Row {
	var rows []Row
	for _, n := range s.notes[folder] {
		if part != "" && s.part[n.ID] != part {
			// 同一层目录的篇散在几个分区时（盘上就是几份同名目录），各档只画自己那几篇。
			continue
		}
		label := n.Title
		if label == "" {
			label = UntitledLabel
		}
		if opts.Draft != nil {
			if t, _, _, ok := opts.Draft(n.ID); ok && t != "" {
				label = t
			}
		}
		rows = append(rows, Row{ID: n.ID, Key: RowKey(part, n.ID), Partition: part, Label: label,
			Pinned: n.Pinned, Depth: depth, Source: AppTagOf(n.Tags), Updated: n.Updated})
	}
	return rows
}

// Flatten 把库摊成屏幕上那一列行。
//
// 规矩四条：同层里文件夹在前、笔记在后；笔记先钉住的、再按 Order；查询命中一篇时
// 把它的整条父链带上，且此时每一层都当作已展开——筛选态里再要点开文件夹，是把
// 「我搜到了什么」这个问题拆成两次点击。
//
// 给了 opts.App 就在最上面多开一档分区（一行一个 notes/ 下面的真目录），下面那一棵
// 按分区各摊一份：同一层目录在两个分区里各有一批篇，树上就出现两次，键不同（见
// Row.Key）而 ID 相同——拖放、改名、删层认的还是 ID，只有展开名单认键。分区那一行
// 自己也在名单里（PartitionKey），没记着的那一档就塌着。
//
// 成环的父链要能自己停下：库里出现环只剩一种可能（别人写坏了数据或旧版迁移留下的），
// 而那一秒如果递归下去，界面就不是慢而是再也画不出来。
func Flatten(l Library, opts TreeOptions) []Row {
	s := scanTree(l, opts)
	var rows []Row
	// 递归得先声明再赋值：walk 在自己身体里叫自己，用 := 那一式还看不见自己。
	var walk func(part, folder string, depth int, visited map[string]bool)
	walk = func(part, folder string, depth int, visited map[string]bool) {
		// 一个文件夹的行紧跟它的子树，而不是先把整层文件夹排完再下钻：屏幕上
		// 挨在一起的两行必须是树上前后相邻的两项，拖放才对得上眼见的落点。
		for _, f := range s.folders[folder] {
			if !s.visibleIn(part, f.ID) {
				continue // 这一层的篇全在别的分区里，这一档里没它什么事
			}
			rows = append(rows, s.folderRow(part, f, depth))
			if visited[f.ID] {
				continue // 环：这一支已经走过，停在这里而不是再下去一遍
			}
			next := map[string]bool{f.ID: true}
			for k := range visited {
				next[k] = true
			}
			// 展开名单认键，但旧设置里存的是裸 ID（分区那一档开出来以前只有那一种形状）：
			// 两个都认，是为了让升级后的第一次打开不显得「我展开的层全塌了」；抄回名单
			// 那一头（keepOpen）写的是键，那些旧条目就此自然退场。
			if s.query != "" || opts.Expanded[RowKey(part, f.ID)] || opts.Expanded[f.ID] {
				walk(part, f.ID, depth+1, next)
			}
		}
		rows = append(rows, s.noteRows(part, folder, depth, opts)...)
	}
	off := 0
	if s.app != "" {
		off = 1 // 分区那一行占了第 0 层，下面的目录与篇整体深一层
	}
	for _, part := range s.partitions() {
		if part != "" {
			rows = append(rows, s.partitionRow(part))
		}
		// 分区那一档折得动，认的还是展开名单里那个 @名 键：目录能折而它不能，六档摊下来
		// 这一棵就永远只有一档是自己想要的形状。part 为空是没开分区那一档（App 空着，
		// partitions() 只给一档根），树上没有那一行也就没有可折的东西。搜索态一律摊开，
		// 理由与 walk 里那一句同——命中的篇得看得见挂在哪一层。
		if part == "" || s.query != "" || opts.Expanded[PartitionKey(part)] {
			walk(part, "", off, map[string]bool{})
		}
	}
	return rows
}

// UntitledLabel 是空标题在屏幕上占位的那一句。库里存的仍是空串：占位串一旦进库，
// 就真的成了一篇叫这个名字的笔记，下次搜索会把它捞出来。
const UntitledLabel = "Untitled"
