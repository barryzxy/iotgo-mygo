package notes

import (
	"slices"
	"testing"
)

// treeFixture 是一份够排三层的库：根上一个文件夹与一篇，文件夹里再一个文件夹与两篇
// （其中一篇钉住），外加一个折叠起来看不见的深层文件夹。
func treeFixture() Library {
	return Library{
		Version: Version,
		Folders: []Folder{
			{ID: "f1", Name: "机房", Parent: "", Order: 0},
			{ID: "f2", Name: "A 排", Parent: "f1", Order: 0},
			{ID: "f3", Name: "收起来", Parent: "", Order: 1},
		},
		Notes: []Note{
			{ID: "root", Title: "根上的", Order: 0},
			{ID: "pin", Title: "钉住的", Folder: "f1", Order: 1, Pinned: true},
			{ID: "plain", Title: "没钉的", Folder: "f1", Order: 0},
			{ID: "deep", Title: "A 排里的", Folder: "f2", Order: 0},
			{ID: "hidden", Title: "看不见的", Folder: "f3", Order: 0},
		},
	}
}

// labels 把行里的标题收成串，比对方便读：断言一串 "机房/根上的" 比断言五行结构清楚得多。
func labels(rows []Row) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Label)
	}
	return out
}

// TestFlattenOrder 说的是屏幕上那一列的顺序：同层里文件夹在前，笔记先钉住再按序号，
// 折叠的那一支不下钻。这三条一旦各算各的，面板与抽屉就会对同一份库排出两个样子。
func TestFlattenOrder(t *testing.T) {
	rows := Flatten(treeFixture(), TreeOptions{Expanded: map[string]bool{"f1": true}})
	// 深度优先：一个文件夹的子树紧跟在它后面，同层里文件夹在前、笔记在后。
	want := []string{"机房", "A 排", "钉住的", "没钉的", "收起来", "根上的"}
	if got := labels(rows); !slices.Equal(got, want) {
		t.Fatalf("顺序不对：\n got %v\nwant %v", got, want)
	}
	// 钉住的排在没钉的前面，即使它的序号更大——fixture 就是这么摆的（pin 是 1、plain 是 0）。
	// 展开 A 排才看得见最深处那一篇。
	down := Flatten(treeFixture(), TreeOptions{Expanded: map[string]bool{"f1": true, "f2": true}})
	if !slices.Contains(labels(down), "A 排里的") {
		t.Fatalf("展开后该有最深处那一篇：%v", labels(down))
	}
	if slices.Contains(labels(down), "看不见的") {
		t.Fatal("没展开的文件夹不该被钻进去")
	}
	// 深度是缩进的唯一依据，算错就把子文件夹画成平级。
	for _, r := range down {
		if r.Label == "A 排" && r.Depth != 1 {
			t.Fatalf("A 排该在第 1 层：%d", r.Depth)
		}
	}
}

// TestFlattenQueryCarriesParentChain 钉的是「搜到一篇却看不见它在哪儿」那件事：命中
// 一篇时整条父链都要上屏，且这时每一层都当作已展开，不必人再点一次。
func TestFlattenQueryCarriesParentChain(t *testing.T) {
	rows := Flatten(treeFixture(), TreeOptions{Query: "A 排里的", Expanded: map[string]bool{}})
	got := labels(rows)
	for _, want := range []string{"机房", "A 排", "A 排里的"} {
		if !slices.Contains(got, want) {
			t.Fatalf("命中行要把父链带上：%v", got)
		}
	}
	if slices.Contains(got, "没钉的") {
		t.Fatalf("没命中的不该留下：%v", got)
	}
}

// TestFlattenFolderNameMatch 说的是命中一个文件夹时，它自己上屏而不是把它的全部
// 内容一起放出来——否则搜「收起来」会把那一支里所有笔记都当成命中。
func TestFlattenFolderNameMatch(t *testing.T) {
	rows := Flatten(treeFixture(), TreeOptions{Query: "收起来"})
	got := labels(rows)
	if !slices.Contains(got, "收起来") {
		t.Fatalf("文件夹名命中要上屏：%v", got)
	}
	if slices.Contains(got, "看不见的") {
		t.Fatalf("文件夹名命中不该把里面的笔记也算命中：%v", got)
	}
}

// TestFlattenDraftIsVisible 钉「拿草稿现值算」那一挡：没落盘的那几行必须能搜到，
// 也必须在列表里显示成新写的标题。
func TestFlattenDraftIsVisible(t *testing.T) {
	lib := treeFixture()
	rows := Flatten(lib, TreeOptions{
		Draft: func(id string) (string, string, []string, bool) {
			if id == "root" {
				return "改过的标题", "根上的\n还没落盘的那几行", nil, true
			}
			return "", "", nil, false
		},
	})
	all := labels(rows)
	if !slices.Contains(all, "改过的标题") {
		t.Fatalf("列表要用草稿里的标题：%v", all)
	}
	matched := labels(Flatten(lib, TreeOptions{
		Query: "还没落盘",
		Draft: func(id string) (string, string, []string, bool) {
			if id == "root" {
				return "改过的标题", "根上的\n还没落盘的那几行", nil, true
			}
			return "", "", nil, false
		},
	}))
	if !slices.Contains(matched, "改过的标题") {
		t.Fatalf("搜索要拿草稿正文命中：%v", matched)
	}
}

// TestFlattenKeepIsScope 是「只看这台机器」那一挡：筛选与查询各管一头，两者同时成立
// 才上屏。
func TestFlattenKeepIsScope(t *testing.T) {
	lib := treeFixture()
	lib.Notes = SetTags(lib, "root", []string{EncodeHostTag(HostRef{ID: "aa", Label: "web01"})}, testNow).Notes
	rows := Flatten(lib, TreeOptions{Expanded: map[string]bool{"f1": true}, Keep: func(n Note) bool { return n.Folder == "f1" }})
	got := labels(rows)
	if slices.Contains(got, "根上的") {
		t.Fatalf("范围外的该筛掉：%v", got)
	}
	if !slices.Contains(got, "钉住的") {
		t.Fatalf("范围内的该留下：%v", got)
	}
}

// partFixture 是一份「同一层目录散在两个分区里」的库：共享库本来就好几个 app 各写各
// 的，"现场" 这一层人建了一次，里面两篇却各站在自己 app 那一段路径下（盘上就是两个同名
// 目录）。另有一个一篇都没有的 "待整理"，用来验空层只在本 app 那一支露面——那正是
// ensureFolderDirs 落它的那一支。
func partFixture() Library {
	return Library{
		Version: Version,
		Folders: []Folder{
			{ID: "f1", Name: "现场", Order: 0},
			{ID: "f2", Name: "待整理", Order: 1},
		},
		Notes: []Note{
			{ID: "mine", Title: "本家的", Folder: "f1", Order: 0, Tags: []string{EncodeAppTag("iotgo-x")}},
			{ID: "theirs", Title: "别家的", Folder: "f1", Order: 1, Tags: []string{EncodeAppTag("iotgo-y")}},
		},
	}
}

// keys 把行身份收成串。分区那一档一开，标签就会重复（同名目录在各档各一行），比对只有
// 键说得清是哪一行。
func keys(rows []Row) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Key)
	}
	return out
}

// TestFlattenPartitions 钉的是分区那一层：本 app 永远排最前，同名目录在每个站着的分区
// 里各显一行（键不同、ID 相同），一篇只出现在它真正落在盘上的那一档。
func TestFlattenPartitions(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{App: "iotgo-x",
		Expanded: map[string]bool{PartitionKey("iotgo-x"): true, PartitionKey("iotgo-y"): true}})
	if got, want := labels(rows), []string{"iotgo-x", "现场", "待整理", "iotgo-y", "现场"}; !slices.Equal(got, want) {
		t.Fatalf("分区那一层的形状不对：\n got %v\nwant %v", got, want)
	}
	// 空的那一层只站在本 app 档里：盘上 ensureFolderDirs 只在那一支建了目录，在别家档
	// 下面凭空画一层空的，只会让人以为那里也有一份。
	byKey := map[string]Row{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	x, y := byKey["iotgo-x/f1"], byKey["iotgo-y/f1"]
	if x.ID != "f1" || y.ID != "f1" {
		t.Fatalf("同名两行认的还是同一个库 ID：%q %q", x.ID, y.ID)
	}
	if x.Key == y.Key {
		t.Fatal("两行撞在同一个键上，展开名单就分不清点的是哪一行")
	}
	if !x.Kids || !y.Kids {
		t.Fatal("两档里都有篇，两边都得给箭头")
	}
	// 分区那一行的键是 PartitionKey（@ 开头），与目录笔记那两形（ID / 「分区/ID」）都撞不上。
	if head := byKey[PartitionKey("iotgo-x")]; !head.IsPartition() || head.Label != "iotgo-x" {
		t.Fatalf("分区行认「有分区名而没有库 ID」：%#v", head)
	}
	if byKey["iotgo-x/f1"].IsPartition() {
		t.Fatal("目录行不该被认成分区行")
	}
	// 展开以后各档只说自己那几篇：一篇只站在盘上那一段路径里。
	open := Flatten(partFixture(), TreeOptions{App: "iotgo-x", Expanded: map[string]bool{
		PartitionKey("iotgo-x"): true, PartitionKey("iotgo-y"): true, "iotgo-x/f1": true, "iotgo-y/f1": true}})
	got := keys(open)
	if !slices.Contains(got, "iotgo-x/mine") || slices.Contains(got, "iotgo-x/theirs") {
		t.Fatalf("本家那一档只该有自己的篇：%v", got)
	}
	if !slices.Contains(got, "iotgo-y/theirs") || slices.Contains(got, "iotgo-y/mine") {
		t.Fatalf("别家那一档只该有自己的篇：%v", got)
	}
	// 没孩子的层不给箭头——这一句是治「箭头点开一屏空」那一条：分区那一档里，某一层
	// 可能整支都空着（篇全在别家），按库里的事实还是会画一枚箭头。
	if byKey["iotgo-x/f2"].Kids {
		t.Fatal("空层不该有箭头")
	}
}

// TestFlattenPartitionFolds 钉分区那一档折得动：名单里没记 @名，那一档就只留它自己一行。
// 少这一条，树上六档就永远全摊着——目录能折而分区不能，等于整棵折不了。
func TestFlattenPartitionFolds(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{App: "iotgo-x",
		Expanded: map[string]bool{PartitionKey("iotgo-y"): true}})
	if got, want := keys(rows), []string{PartitionKey("iotgo-x"), PartitionKey("iotgo-y"), "iotgo-y/f1"}; !slices.Equal(got, want) {
		t.Fatalf("折掉的那一档还摊着子行：\n got %v\nwant %v", got, want)
	}
	// 分区行自己仍要在场，而且得带着箭头：折起来那一档看不见孩子，全靠这一句「里面还有」。
	byKey := map[string]Row{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	if shut := byKey[PartitionKey("iotgo-x")]; !shut.IsPartition() || !shut.Kids {
		t.Fatalf("折掉的分区行丢了箭头，这一档从此开不了：%#v", shut)
	}
	// 搜索态不认折叠：命中的篇得看得见，哪怕它站在一档塌着的分区里。
	hit := Flatten(partFixture(), TreeOptions{App: "iotgo-x", Query: "本家的",
		Expanded: map[string]bool{}})
	if got := keys(hit); !slices.Contains(got, "iotgo-x/mine") {
		t.Fatalf("搜索态里那一档没摊开：%v", got)
	}
}

// TestFlattenWithoutAppKeepsOldShape 钉的是兼容：不给 opts.App 就一层分区都不画，
// 键等于 ID，形状与开这一档以前逐字节相同。导出那条线走的就是这一档——它要的是目录
// 结构本身，与盘上分了几格无关。
func TestFlattenWithoutAppKeepsOldShape(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{Expanded: map[string]bool{"f1": true}})
	for _, r := range rows {
		if r.Key != r.ID || r.Partition != "" || r.IsPartition() {
			t.Fatalf("没开分区那一档却带出了分区：%#v", r)
		}
	}
	if got, want := labels(rows), []string{"现场", "本家的", "别家的", "待整理"}; !slices.Equal(got, want) {
		t.Fatalf("老形状变了：\n got %v\nwant %v", got, want)
	}
}

// TestFlattenLegacyExpandedIDStillOpens 钉的是升级那一次：旧设置里的展开名单存的是裸
// ID（那一档还没开出来时只有那一种形状），第一次打开就得带着子行上来，否则人只当自己
// 展开的层全塌了。
func TestFlattenLegacyExpandedIDStillOpens(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{App: "iotgo-x", Expanded: map[string]bool{
		"f1": true, PartitionKey("iotgo-x"): true, PartitionKey("iotgo-y"): true}})
	if got := keys(rows); !slices.Contains(got, "iotgo-x/mine") || !slices.Contains(got, "iotgo-y/theirs") {
		t.Fatalf("裸 ID 那一条该在两档里都顶得开：%v", got)
	}
}

// TestFlattenDiskPartitionWinsOverTag 说的是判据取的是磁盘而不是标签：一篇的 .md 已经
// 躺在 notes/iotgo-z/ 下面（别人搬过或从文件管理器里丢进来的），树上就该说它在 iotgo-z，
// 否则树与文件管理器各说一套，而这一层存在的理由正是后者。
func TestFlattenDiskPartitionWinsOverTag(t *testing.T) {
	lib := partFixture()
	for i := range lib.Notes {
		if lib.Notes[i].ID == "theirs" {
			lib.Notes[i].External = NotesDirName + "/iotgo-z/现场/别家的.md"
		}
	}
	got := keys(Flatten(lib, TreeOptions{App: "iotgo-x", Expanded: map[string]bool{
		"iotgo-x/f1": true, "iotgo-z/f1": true, PartitionKey("iotgo-x"): true,
		PartitionKey("iotgo-y"): true, PartitionKey("iotgo-z"): true}}))
	if !slices.Contains(got, "iotgo-z/theirs") {
		t.Fatalf("盘上那一段说了才算：%v", got)
	}
	if slices.Contains(got, "iotgo-y/theirs") {
		t.Fatalf("标签与盘上不一致时不该两档都画出这一篇：%v", got)
	}
}

// TestFlattenDiskPartsOpenEmptyPartitions 钉分区这一档认的是磁盘事实：notes/ 下面刚建好
// 的 iotgo-w 还一篇没挂，树上也得有它一行——文件管理器里看得见而树里看不见，这一档就白
// 开了。它没有箭头（Kids 为假），等有篇落进去才随普通分区自己上名单。库里根上的目录名
// （"现场"）不许被盘上那一段顶成分区：那一层在本 app 档里已经有一行，再来一档就是一个
// 目录两行。
func TestFlattenDiskPartsOpenEmptyPartitions(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{App: "iotgo-x", Expanded: map[string]bool{
		PartitionKey("iotgo-x"): true, PartitionKey("iotgo-y"): true, PartitionKey("iotgo-w"): true},
		Parts: []string{"iotgo-x", "iotgo-w", "现场"}})
	if got, want := labels(rows), []string{"iotgo-x", "现场", "待整理", "iotgo-w", "iotgo-y", "现场"}; !slices.Equal(got, want) {
		t.Fatalf("盘上空档没摊进来：\n got %v\nwant %v", got, want)
	}
	byKey := map[string]Row{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	if empty := byKey[PartitionKey("iotgo-w")]; !empty.IsPartition() || empty.Kids {
		t.Fatalf("空档该是一行没有孩子的分区：%#v", empty)
	}
}

// TestFlattenQueryDropsEmptyPartitions 说的是搜索那一挡：空着的盘上目录不掺进命中里。
// 搜索态里分区名单只数真带着命中的那几档，挂不上任何一行的空档这时候只是噪音。
func TestFlattenQueryDropsEmptyPartitions(t *testing.T) {
	rows := Flatten(partFixture(), TreeOptions{App: "iotgo-x", Query: "本家的",
		Expanded: map[string]bool{}, Parts: []string{"iotgo-w"}})
	if got := labels(rows); !slices.Equal(got, []string{"iotgo-x", "现场", "本家的"}) {
		t.Fatalf("搜索态里空档冒出来了：%v", got)
	}
}
