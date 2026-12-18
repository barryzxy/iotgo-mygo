package notebook

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tree 是那一列下面那一棵：目录与笔记同列。箭头、缩进、名字与选中那一行归库的
// data.Tree，这里只管五件事——把摊平的行叠回嵌套、把展开名单在 settings 与
// ui.Selection 之间来回搬、名字右边那一截（时间、命中、钉住、来源）、拖到目录或分区那一行
// 上换层与换档、以及目录那一行的右键菜单（改名与删层）。顶上那一排在 asideHead，两栏三栏
// 那一档不做了——窗口够宽，一棵树既看得开也筛得动。
//
// 为什么行还是 notes.Flatten 摊出来的、而不是直接给树喂一棵嵌套：摊平那一份同时管着
// 搜索命中、分区摊层、层内排序与父链成环，而拖放要的就是「屏幕上挨着的两行正是树上
// 相邻的两项」这个性质。再写一份递归只会让那两条规矩分家。
func (nw *Window) tree() {
	a := nw.a
	rows := notes.Flatten(a.noteLib, a.noteTreeOptions(&nw.view))
	// 新出现的分区当场摊开，靠的是先看一眼摊出来的行：Flatten 每一档分区都发一行（塌着
	// 也发），所以「盘上有哪几档」不用另算一份名单去猜——猜那份还得再扫一遍库，而多扫的
	// 那一遍每帧都跑。真补过才重摊一次，日常那一帧仍是一次摊平。
	if nw.seedParts(rows) {
		rows = notes.Flatten(a.noteLib, a.noteTreeOptions(&nw.view))
	}
	// 空不空要按「这一棵里到底还有没有东西」判，不能交给 data.Tree 那个 len(items)==0：
	// 给了 opts.App，本 app 那一档分区就永远有一行（tree_scan.partitions 的规矩——刚建库、
	// 一篇还没有时那一档也得看得见），于是列表永远非空，treeEmpty 那三档一句都轮不到。
	// 也不能只看本帧有没有摊出内容行：把人唯一那一档折掉以后就只剩分区行了，那一判会把
	// 整棵换成一句「没有笔记」。所以认的是分区行自己带来的那句 Kids（hasIn 按筛过的账算）：
	// 塌着的档里还有东西，这一棵就照画。
	if !slices.ContainsFunc(rows, func(r notes.Row) bool { return !r.IsPartition() || r.Kids }) {
		nw.treeEmpty()
		return
	}
	items := nw.treeItems(rows)
	// 光标跟着选中走：选中只有一处（view.Selected），它可能因为新建、删除或另一台
	// 机器上的窗口而变；反过来说，人在树里按方向键时库会先把那一行写成 chosen，所以
	// 这里推出来的还是他停下的那一行。推的是键不是 ID：分区那一档开着时一篇只在一个
	// 分区里有行，但同一层目录在几个分区下各有一行，ID 说不清是哪一行。选中的篇不在
	// 这一帧的行里（被筛走 / 折叠 / 删了）时键是空串，交给库归到「无」——它按 key 找
	// 行，找不到就是 -1，不会让零值恰好压在首行上，害得第一次点击不触发变更、那篇永远
	// 打不开。
	nw.treeChosen = nw.treeKeys[nw.view.Selected]
	nw.syncOpen(items)
	// 选中那一行一直涂强调色，别让它「键盘焦点一走就变灰」。MyGo 的列表默认按 AppKit
	// 的规矩办事：焦点在谁身上，谁才把选中行涂强调色。这一棵不吃这一套——上下键平时全
	// 被右边正文那个编辑器拿走了，焦点几乎不回树上，于是刚点开的那一篇立刻掉进灰那一
	// 支，连悬停都不再回应，满屏看着像没选中。旋钮走库的 TreeOptions.KeepAccent：1.0 的
	// Tree 不再把滚动与行身份外借给宿主（旧版那个 State: &nw.treeList 的字段没了），
	// 强调色与滚动位置都由它自己那一格状态管。
	// RowPadding 取密集那一档（库的文档给树与文件名单点了 InsetBar）：行的空气只有一
	// 个旋钮，就是这一档。字号必须自己补——老代码每行写死 12 DIP，库按主题的 rem 走，
	// 不接就变成 14 上下；FontSize 会向后代继承，整棵上链一次就够。
	data.Tree(a.tr("Notes"), items, nw.openSet(), &nw.treeChosen, data.TreeOptions{
		Expand:     a.tr("Expand %s"),
		RowPadding: theme.InsetBar,
		RowHeight:  noteRowHeight,
		KeepAccent: true,
		Tap:        nw.enterFolder,
		Picked:     nw.treePicked,
		Folded:     nw.folderFolded,
		Drag:       nw.noteRowDrag,
		Takes:      nw.noteRowTakes,
		Drop:       nw.noteRowDrop,
		Menu:       nw.noteRowMenu,
		Empty:      nw.treeEmpty,
	}).Key("note-tree").Style(style.Grow(1), style.MinHeight(0), style.FontSize(12))
	nw.keepOpen()
}

// treePicked 是叶子那一下的「换一篇在读」：库只把 chosen 改了，正文、闸门、settings
// 都在这接。1.0 的视图只装配一轮，旧代码放在装配末尾的差推导（读 nw.treeChosen 比
// view.Selected）不会再有第二跑，所以换身份这条路只能由库的回调当场报——目录行归
// Tap（enterFolder），这里来的只会是叶子。查的还是这一帧那本簿子 nw.treeRows：
// 簿子按装配时摊平的全量行建（塌着的层也登记），库自己动态重排的只是可见行，
// 键 → 行的对应不会因折叠失效。
func (nw *Window) treePicked(key string) {
	row, ok := nw.treeRows[key]
	if !ok || row.Folder {
		return
	}
	nw.openNote(row.ID)
	// 闸门没过（上一篇草稿存不进去）时 openNote 整次不改，可库已经把光标写到这一行：
	// 当场把光标按回真正在读的那一篇，host 轮询会在下一拍把它推回库的信号，
	// 不让「高亮在一篇、正文在另一篇」停住在屏幕上。
	if nw.view.Selected != row.ID {
		nw.treeChosen = nw.treeKeys[nw.view.Selected]
	}
}

// noteRowOf 从这一帧的簿子里取某一篇所在的那一行。一篇只在一个分区里有行（分区那一段
// 取的是磁盘上的路径），所以按 ID 反查键是唯一的。
func (nw *Window) noteRowOf(id string) (notes.Row, bool) {
	key, ok := nw.treeKeys[id]
	if !ok {
		return notes.Row{}, false
	}
	row, ok := nw.treeRows[key]
	return row, ok
}

// treeEmpty 是空列那一句：搜索没命中与一本还没动笔，是两件事。tree 在这一棵里真没有
// 东西时只画这一句、不画列表（列表自己会 Grow(1) 把那一格占满，空状态就被顶到底下去了），
// 所以这几档就是这一棵的全部话。「那个 app 没写过」那一档随来源筛选一起撤了：分区那一层
// 在场，哪一档是空的肉眼就看得见，不用再替人说一遍。
//
// 范围那一挡要单说一句：它是唯一一个「肉眼看不见原因」的空——那一挡露面过、人按下去了，
// 而这台机器一篇没有（库里挂的是别的机器）。只说「没有笔记」会把人引向再建一篇，
// 而该拨的是上面那一排。
func (nw *Window) treeEmpty() {
	a := nw.a
	title, desc := a.tr("No Notes"), a.tr("Write one with the plus above.")
	if nw.view.Query != "" {
		title, desc = a.tr("Nothing Found"), a.tr("No note matches what you typed.")
	} else if a.scopeOn(&nw.view) {
		title, desc = a.tr("Nothing Found"), a.tr("Nothing here is tagged with this machine.")
	}
	empty(emptyProps{icon: "notebook-text", title: title, desc: desc, page: true})
}

// treeItems 把 notes.Flatten 摊平的那一列叠回 data.Tree 要的嵌套，顺手把这一帧的两本
// 簿子填好（键 → 行、库 ID → 键）。靠的就是摊平时那条「一个文件夹的行紧跟它的子树」
// 的规矩。
//
// 万一数据写坏、出现了没有父行在前的更深一行，这一层就地收束：宁可少画几行，也不能让
// 递归在坏数据上转不完——那一来整扇窗口就再也没有下一帧了。
func (nw *Window) treeItems(rows []notes.Row) []data.Item {
	at := 0
	nw.treeRows = make(map[string]notes.Row, len(rows))
	nw.treeKeys = make(map[string]string, len(rows))
	return nw.treeLevel(rows, &at, 0)
}

// treeLevel 吃一层：`at` 是整列行上共同的读数，depth 是本层那几行的 Depth。撞见比
// depth 浅的行就是本层结束，交回上一层去接。行身份用 Row.Key——分区那一档开着时同一层
// 目录在几个分区下各有一行，库 ID 在树里不再一行一键；而「下面还有没有东西」也不用再
// 回库里猜：摊树那一头按分区算过账，直接带在 Row.Kids 上。
func (nw *Window) treeLevel(rows []notes.Row, at *int, depth int) []data.Item {
	a := nw.a
	var out []data.Item
	for *at < len(rows) && rows[*at].Depth == depth {
		row := rows[*at]
		*at++
		nw.treeRows[row.Key] = row
		if !row.Folder {
			// 只给笔记记一本反查的：一篇只在一个分区里有行，键是唯一的。目录那一行不记，
			// 同一层在几个分区下各有一行，反查回来的是最后那一个，不如不给。
			nw.treeKeys[row.ID] = row.Key
		}
		name := row.Label
		if name == notes.UntitledLabel {
			// 占位串在纯函数包里，翻译只能在画的时候补：库里存的仍是空标题。
			name = a.tr("Untitled")
		}
		item := data.Item{Key: row.Key, Name: name, Folder: row.Folder, Kids: row.Kids}
		if row.Folder {
			item.Children = nw.treeLevel(rows, at, depth+1)
			if row.IsPartition() {
				// 分区那一档用目录树那枚图标（它就是盘上的一层目录），不取库默认的
				// "folder"：这一棵里真有一批「库里的目录」，两枚分开才说得清哪一层是
				// 人建的、哪一层只是盘上落出来的。
				item.Icon = "folder-tree"
			}
		} else {
			// 笔记用领域里那枚（一篇便签），库默认的 "file" 太泛：这一列全是便签。
			item.Icon = "sticky-notes"
			// 名字右边那一截交给库在行那一趟里画（Item.Trailing）：闭包抓的是这一行
			// 自己的副本，不是游标。目录那一行没有可说的——没来源、没钉住、没时间，
			// 命中那一句也只问笔记。
			item.Trailing = func() { nw.rowTail(row) }
		}
		out = append(out, item)
	}
	return out
}

// seedParts 给没见过的那几档分区补一笔展开。Flatten 现在认名单里那个 @名 才摊开那一档
// （折不折归人管），可老 settings 里从没写过这种键：不补这一笔，升级后的第一次打开就是
// 全塌着，人只当笔记被删了。补的依据是 view.Parts 那份「已经见过的分区名」——只补真没
// 见过的，第二回就不再替人把他折掉的那一档顶开；名单里只留这一帧还站着的档，盘上没了的
// 顺手摘掉，同名那一档再建起来时算新的一档、重新摊开。空档不进名单也不补：它没有孩子、
// 没有箭头，写进名单只是给 settings 添一条再也按不动的键（它哪天有了孩子再补）。
//
// 补过就返回 true，调用那一头要重摊一遍——不然这一帧画出去的仍是塌着的那一份。
func (nw *Window) seedParts(rows []notes.Row) bool {
	seen := noteExpandedSet(nw.view.Parts)
	present := make(map[string]bool, len(rows))
	var added bool
	var keep []string
	for _, row := range rows {
		if !row.IsPartition() {
			continue
		}
		present[row.Partition] = true
		if seen[row.Partition] || !row.Kids {
			continue
		}
		nw.view.Expanded = noteExpand(nw.view.Expanded, row.Key, true)
		keep = append(keep, row.Partition)
		added = true
	}
	for _, part := range nw.view.Parts {
		// 见过的老档原样留着（人折掉的那一档正靠这一句不再被顶开），重复的那一条跳过。
		if present[part] && !slices.Contains(keep, part) {
			keep = append(keep, part)
		}
	}
	if added || len(keep) != len(nw.view.Parts) {
		nw.view.Parts = keep
		nw.viewChanged()
	}
	return added
}

// syncOpen 把 settings 里那份名单摊给这一帧的 ui.Selection。展开态有两个真相是没办法
// 的事：ui.Selection 进不了 settings 的 JSON（字段非导出），[]string 又是库要的输入，
// 于是每帧画前铺一次、画完抄一次（keepOpen）。铺的时候只认这一帧真有的那些行键：名单
// 里残留的旧键（删掉的层、搬走的目录）就此退场，不必另写一次清理。
//
// 搜索态例外——那时 Flatten 把每一层都当作已展开（否则人搜到的东西看不见它挂在哪一层），
// 那份展开是筛出来的，谁也没选过：不铺满就画不出那些已经在屏幕上的子行。
func (nw *Window) syncOpen(items []data.Item) {
	open := noteExpandedSet(nw.view.Expanded)
	want := make(map[string]bool, len(open)+len(items))
	var walk func(is []data.Item)
	walk = func(is []data.Item) {
		for _, it := range is {
			if it.Folder {
				// 两种键形都认，为的是升级后那一次不显得「我展开的层全塌了」：老名单里
				// 存的是裸库 ID（分区那一档开出来以前只有那一种形状）。抄回名单那一头
				// 写的总是行键，旧条目就此自然退场。
				row := nw.treeRows[it.Key]
				legacy := row.ID != "" && row.ID != it.Key && open[row.ID]
				if nw.view.Query != "" || open[it.Key] || legacy {
					want[it.Key] = true
				}
			}
			walk(it.Children)
		}
	}
	walk(items)
	// 这一抄本写成 Watch：1.0 的装配体里直接写信号会被报出来，而 Watch 的 apply 与
	// 事件处理一样允许改信号。apply 当场就跑一次，所以树与 keepOpen 在同一帧读到的
	// 仍是抄好的形状；compute 读这一格集合本身，短了长了都会再对一次。
	ui.Watch(nw.openSet().Len, func(int, int) {
		// 先收齐再删：PeekKeys() 拍了一份快照，但边遍历边改那一格集合仍然容易漏掉后面的 key。
		have := make(map[string]bool, len(want))
		var gone []string
		for _, key := range nw.openSet().PeekKeys() {
			have[key] = true
			if !want[key] {
				gone = append(gone, key)
			}
		}
		for _, key := range gone {
			nw.openSet().Delete(key)
		}
		for id := range want {
			if !have[id] {
				nw.openSet().Add(id)
			}
		}
	})
}

// keepOpen 把这一帧张着的层抄回 settings 那份名单，变了才落盘。搜索态整段跳过：那时
// 每一层张着是筛出来的形状，抄回去会让人一清空搜索框就发现「我什么时候展开了这么多
// 层」。代价是搜索态点箭头只生效一帧，下一帧 syncOpen 又按筛出来的形状铺回去——那一
// 态里箭头本来就不该回答第二问，Flatten 连折叠都不肯认。
func (nw *Window) keepOpen() {
	if nw.view.Query != "" {
		return
	}
	keys := make([]string, 0, nw.openSet().PeekLen())
	for _, key := range nw.openSet().PeekKeys() {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	have := noteExpandedSet(nw.view.Expanded)
	if len(have) == len(keys) {
		same := true
		for _, key := range keys {
			if !have[key] {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	nw.view.Expanded = keys
	nw.viewChanged()
}

// rowTail 是一行名字右边那一截：时间、命中在第几行、钉住那一枚、来源那一枚。名字、
// 缩进、箭头与图标都不在这里——那是库的 Tree 管的，两处各画一半才会对不齐。
func (nw *Window) rowTail(row notes.Row) {
	a := nw.a
	c := ui.Current()
	p := nw.ink()
	// 时间挤在名字右边那一小格，而不是另起一行：这一列只有 noteTreeWidth 宽，一行变两排的
	// 话三四十篇就看不见底了。说的是「最后一次动它是什么时候」——共享库里另一扇窗口（或另
	// 一个 app）改过哪一篇，扫一眼就该看出来，不必一篇篇点开。整串时刻挂在悬停上：屏幕上
	// 那一格放不下，而朗读者念的也就这一句「3 天前」——文本节点没单独设名就读屏幕上那几个
	// 字，与底下状态栏那一句同一个口径，这里不多设一个名字把看见的那句顶掉。颜色用
	// p.muted 而不是 p.faint：后者是拿 TextMuted 与背景对半混的，画图标还行，10 号的字
	// 落在选中那一行的强调色底上就看不见了。
	//
	// 必须先转成本地时区再说话：落在盘上的是 UTC 那一串（stamp 故意如此，换机器读同一份库
	// 才不会看见「未来的笔记」），直接拿它算「今天几点」会让凌晨改的那一篇显示成昨天，
	// Ago 进到跨年那一挡时也比错了年份。
	if edited, err := notes.ParseStamp(row.Updated); err == nil {
		at := edited.Local()
		when := typography.Text(a.ago(at, c.Now()), typography.TextOptions{Color: p.muted,
			Size: 10}).Style(style.Shrink(0))
		overlay.RichTooltip(when, "", a.trf("Last edited %s", at.Format("2006-01-02 15:04")))
	}
	// 搜索态在行右边说一声命中在第几行：命中可能在正文第十行、也可能在第三百行，
	// 只把标题列出来会让人一行行翻。按下去切到编辑态并跳过去。
	if line, ok := nw.noteHitLine(row); ok {
		cell := ui.Row().Key("note-hit-"+row.ID).Style(style.Cursor(style.CursorPointer), style.BorderColor(p.hairline), style.BorderWidth(1), style.Radius(7), style.Padding(1, 5), style.NoShrink(true), style.Align(style.Center), style.Gap(3))
		typography.Text(a.trf("Line %d", line), typography.TextOptions{Lines: 1,
			Color: p.muted,
			Size:  10})
		overlay.RichTooltip(cell, "", a.tr("Open the editor at that line."))
		cell.OnClick(func() {
			nw.noteJumpLine(row.ID, line-1)
		})
	}
	if row.Pinned {
		badge(a.tr("Pinned"), display.BadgeOptions{Variant: display.BadgeNeutral})
	}
	if row.Source != "" && row.Source != a.o.App {
		// 本 app 写的那几十篇不戴这一枚：共享库里它才是「自己的」，每行都贴一个
		// 同样的名字只剩下噪。分区那一层认的是盘上那一段，与来源标签可以对不上——
		// 这一枚说的是标签，两枚各讲各的，留着才有「搬家没洗标签」这条线索。
		badge(row.Source, display.BadgeOptions{Variant: display.BadgeNeutral})
	}
}

// noteKeyList 把展开那份 map 收成一列排好的键。名单在 settings 里是数组，顺序不定就会每
// 次保存都写出一版「内容一样、字节不一样」的设置，另一个窗口跟着白读一次。
func noteKeyList(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	slices.Sort(out)
	return out
}

// noteTreeOptions 是给算式的输入：展开名单、搜索串、盘上分区名单，以及草稿的现值。
// 草稿那一挡必须递进去，否则人一边打正文一边看不见自己刚写的字出现在搜索结果里。
//
// App 是本 app 的名字，摊树时按 notes.LayoutOf 给每一篇认它在盘上落在哪一格分区（盘上
// 已在的那一段 → @App 来源标签 → 本 app 兜底），树上那一层就是这一段的投影。传空串就
// 是老形状（没有分区这一层）：导出那条线走的正是这一档，它要的是目录结构本身，与盘上
// 分了几格无关。
//
// Parts 是缓存下来的盘上名单（noteScanParts 在每次读盘与写盘后刷新，绘制那一趟不做
// IO）：notes/ 下面刚建好还空着的目录也上树——这一档说的是磁盘上有什么，光从篇倒推
// 会漏掉文件管理器里明明看得见的那一层。来源那一挡随它一起撤了：分区行已经站在树顶，
// 「谁写的」由行站在哪一档说清，不必再有一个能筛空整棵的下拉。
//
// Keep 只剩范围那一挡（「只看这台机器」），它不看 Query、与搜索各管一头；没接 Host 钩子
// 或那一挡没被按下去时是 nil，也就是全都要。
func (b *Book) noteTreeOptions(v *View) notes.TreeOptions {
	return notes.TreeOptions{
		App:      b.o.App,
		Expanded: noteExpandedSet(v.Expanded),
		Query:    v.Query,
		Keep:     b.scopeKeep(v),
		Parts:    b.noteParts,
		Draft: func(id string) (string, string, []string, bool) {
			d := b.noteDrafts[id]
			if d == nil || d.state == nil || d.state.Buffer == nil {
				return "", "", nil, false
			}
			return d.title, d.state.Buffer.String(), d.tags, true
		},
	}
}

// scopeShown 说「这台机器」那一排此刻该不该露面。两个条件缺一不可：认不出从哪台机器
// 进来的（宿主没接钩子，或人是从菜单开的窗口），以及库里一篇都没挂机器——后者是
// notes.HasHostLinked 那句 doc 说的现实：挂接标签只有迁移那一路会写，绝大多数库里
// 那一挡画出来只会把人筛进一句空状态。
func (b *Book) scopeShown() bool {
	return b.host().Known() && notes.HasHostLinked(b.noteLib)
}

// scopeOn 说这一棵现在是不是真的在按机器筛。画那一排与筛那些行共用这一个判词，分成
// 两处写迟早会不一致：只藏控件不筛人，是一棵出不来的满树；只筛人不藏控件，是一挡
// 没人看得见、又按不回去的按钮。settings 里那句 scope 在宿主换了机器或撤了钩子之后
// 仍然读得回来，靠的就是这一句把它按回「全都要」。
func (b *Book) scopeOn(v *View) bool {
	return v.Scope == noteScopeHost && b.scopeShown()
}

// scopeKeep 是把 view 与当前那台机器折成算式输入的那一步。不在这一挡就给 nil——
// TreeOptions 把 nil 读成「没有范围筛选」，文件夹要不要下钻算的就是这一格。
func (b *Book) scopeKeep(v *View) func(notes.Note) bool {
	if !b.scopeOn(v) {
		return nil
	}
	return notes.HostKeep(b.host())
}
