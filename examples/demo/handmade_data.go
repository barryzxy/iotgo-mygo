package main

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一段是 data 那几件的手写示例。TreeGrid 带类型参数，反射拿不到一个实例化好的调用
// （`data.TreeGrid` 不写死 Item 就不是个值），所以 demogen 把它列进 generics 而不是
// comps：卡片只有在这里写了示例才存在。数据照那张层级表的用法摆——一列带层级的名字、
// 归属、地区、月费，页脚把勾着的行合计出来。

// spendRow 是示例里的一行账。Name 兼作 key：同一张账上不会重名，而懒加载要的正是
// 这种确定性身份（换一批根行，取回来的孩子还认得原先那一枝）。
// kids 是本帧带着的孩子；nil 且 lazy 才叫「我没带，去问 Load」，交回空切片才是叶子。
type spendRow struct {
	Name   string
	Owner  string
	Region string
	Cost   int
	kids   []spendRow
	lazy   bool
}

// dataHand 是这张表要宿主自己养的那几样。件一律「指针进、回调出」：哪些枝开着、
// 哪些行勾着、按哪一列排、根行是哪一批，都在宿主手里；这些数不放进包级变量，
// 点完就无从断言。
type dataHand struct {
	roots   *ui.Signal[[]spendRow] // 根行给信号，示范 roots 收的是 ui.ListValue
	prod    []spendRow             // 两批账，换根就在这两份之间跳
	sandbox []spendRow
	open    *ui.Set[string]
	sel     *ui.Set[string]
	sort    ui.SortOrder // 表头点出来的排序写回宿主这份
	test    bool         // 现在摊着的是测试那批账还是生产的

	folded  string // 最近一次折叠，写成 "key=true"
	checked int    // Checked 报了几次
	loaded  string // 最近一次取子的 key
	picked  string // 光标最近落到哪一行
}

// handSpendLazy 是「本帧没带着」的那几枝，按 key 现取。示例当场答完，不去碰墙钟：
// 件照样走它那条异步、排队、最多四趟的路，这段示例要的只是这条路走得通。
var handSpendLazy = map[string][]spendRow{
	"数据平台": {
		{Name: "ingest 节点", Owner: "数据组", Region: "us-east", Cost: 1510},
		{Name: "存算分离集群", Owner: "数据组", Region: "us-west", Cost: 2800},
	},
	"回归数据湖": {{Name: "对象存储", Owner: "测试组", Region: "us-east", Cost: 430}},
}

// handSpendCost 把两批账的 key 映到月费：页脚那句只拿到 key 列表，合计得靠宿主自己
// 留着这张表——件的承诺是「按屏幕顺序把勾着的 key 递给你」，不是替你算账。
var handSpendCost = map[string]int{}

// spendSeed 拼一份开局状态：两枝本帧带着孩子、一枝要现取、一行确认是叶子。
// 生产那批里开着一枝（API 网关），另一枝（数据平台）合着等取子；其中一条孩子的名字
// 长得能吃掉整列——深一层的标签挤不挤得下只能用人眼验（见 checkHandTreeGrid 末尾），
// 无障碍树读不到省略号，测试也读不到。
func spendSeed() dataHand {
	prod := []spendRow{
		{Name: "API 网关", Owner: "平台组", Region: "eu-west", Cost: 1820, kids: []spendRow{
			{Name: "网关-a", Owner: "平台组", Region: "eu-west", Cost: 640},
			{Name: "网关-b · 三条监听器 · 两个可用区 · 含公网出口流量计费", Owner: "平台组", Region: "eu-north", Cost: 1180},
		}},
		{Name: "数据平台", Owner: "数据组", Region: "us-east", Cost: 4310, lazy: true},
		{Name: "缓存集群", Owner: "平台组", Region: "ap-south", Cost: 940},
	}
	sandbox := []spendRow{
		{Name: "沙箱网关", Owner: "平台组", Region: "eu-west", Cost: 210, kids: []spendRow{
			{Name: "沙箱-a", Owner: "平台组", Region: "eu-west", Cost: 120},
		}},
		{Name: "回归数据湖", Owner: "测试组", Region: "us-east", Cost: 760, lazy: true},
	}
	for _, batch := range [][]spendRow{prod, sandbox} {
		for _, row := range batch {
			handSpendCost[row.Name] = row.Cost
			for _, kid := range row.kids {
				handSpendCost[kid.Name] = kid.Cost
			}
		}
	}
	for _, kids := range handSpendLazy {
		for _, kid := range kids {
			handSpendCost[kid.Name] = kid.Cost
		}
	}
	// 根行用 NewSignalFunc：默认的相等判据是 ==，而切片比不了，不递 Equal 的话每一次
	// Set 都被当成「变了」，示例页那一整轮遍历会跟着白重画。这里比名字清单就够。
	return dataHand{
		roots:   ui.NewSignalFunc(prod, sameSpend),
		prod:    prod,
		sandbox: sandbox,
		open:    ui.NewSet[string]("API 网关"),
		sel:     ui.NewSet[string](),
	}
}

// sameSpend 说两批根行算不算同一张账：只比条数与名字，示例换根只动这两样。
func sameSpend(a, b []spendRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

// handData 声明即拼好，而不是等谁先叫一遍 resetDataHand：示例页那一整轮遍历
// （walkedApp）不会先重置，冷着画一张表当场就 panic，而手写舞台一 panic 就约下一轮
// 重画，整页从此在「崩一次、重画一次」里出不来。
var handData = spendSeed()

// resetDataHand 把那份宿主状态收回开局：上一段检查已经把它点脏（开过枝、勾过行、
// 换过根），下一段不能拿点脏的那份当开局。
func resetDataHand() { handData = spendSeed() }

// handSpendCols 是那四列。ID 是排序与列宽列位记账用的名字，所以每列都得有一个；
// 名字那一列标成 RowHeader，读屏的人听到的是「这一格在给整行命名」。
var handSpendCols = []ui.TableColumn{
	{ID: "name", Title: "服务", Width: 220, Sortable: true, RowHeader: true},
	{ID: "owner", Title: "归属", Width: 110},
	{ID: "region", Title: "地区", Width: 100},
	{ID: "cost", Title: "月费", Width: 120, Align: style.End, Sortable: true},
}

// handSpendCell 画宿主给的第 col 列。col 按 cols 数：勾选列由件前插，不在这里占位。
// 名字那一格读了件递来的 ctx——取子中与取子失败各换一句说法，而读数一律读进绑定：
// 视图只装配一轮，装配时取一次就定死了，取子落定也不会换脸。
func handSpendCell(row spendRow, col int, ctx data.TreeGridCell) {
	switch col {
	case 0:
		ui.Text(func() string {
			switch {
			case ctx.Loading():
				return row.Name + "（正在取这一枝）"
			case ctx.LoadError():
				return row.Name + "（取子失败，行上有重试）"
			}
			return row.Name
		}).Style(style.SingleLine(true), style.Ellipsis("…"))
	case 1:
		kit.Muted(row.Owner)
	case 2:
		ui.Text(row.Region)
	case 3:
		// 钱交给 typography.Money：它按区域设置排出货币码与两位小数。
		typography.Money(float64(row.Cost), "CNY")
	}
}

// handTreeGrid 画出这张层级表。三样东西只有手写示例摆得出来：真正有层级的数据、
// 一列要现取的枝，以及页脚那句跟着勾选走的合计。
func handTreeGrid(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Gap(t.Space(2))).Children(func() {
		// 换根那一下证明 roots 收的是 ui.ListValue 而不是切片：不重挂整件，行区在
		// 绑定里现读，连「这张账上还没有行」那句也跟着根走。
		handToggle(a, "换成测试环境的账", handData.test, func() {
			handData.test = !handData.test
			if handData.test {
				handData.roots.Set(handData.sandbox)
			} else {
				handData.roots.Set(handData.prod)
			}
		})
		data.TreeGrid("云账单", handData.roots, func(row spendRow) string { return row.Name },
			func(row spendRow) []spendRow { return row.kids }, handSpendCols, handSpendCell,
			data.TreeGridOptions[spendRow, string]{
				Expanded:  handData.open,
				Selected:  handData.sel,
				Sort:      &handData.sort,
				RowLabel:  func(row spendRow) string { return row.Name },
				RowHeight: 34,
				Fill:      true,
				Compare: func(col string, x, y spendRow) int {
					switch col {
					case "name":
						return strings.Compare(x.Name, y.Name)
					case "cost":
						return cmp.Compare(x.Cost, y.Cost)
					}
					return 0
				},
				// 懒加载那一枝：宿主只说得出「还能再展开」，孩子不在本帧上。
				HasKids: func(row spendRow) bool { return row.lazy },
				Load: func(_ context.Context, key string) ([]spendRow, error) {
					return handSpendLazy[key], nil
				},
				Loaded: func(key string, err error) { handData.loaded = key },
				Folded: func(key string, open bool) {
					handData.folded = fmt.Sprintf("%s=%t", key, open)
				},
				Picked:  func(key string) { handData.picked = key },
				Checked: func() { handData.checked++ },
				// 页脚那句跟着勾选走：空选择时它给的就是提示。
				ShowFooter: true,
				Summary: func(keys []string) string {
					if len(keys) == 0 {
						return "勾几行看看这个月的账"
					}
					sum := 0
					for _, k := range keys {
						sum += handSpendCost[k]
					}
					return fmt.Sprintf("已选 %d 行 · 合计 ¥%d / 月", len(keys), sum)
				},
				Reset: "清空勾选",
				// 抄走的正是勾着的这些行：制表符分列，粘进表格就是四列。
				CopyText: func(rows []spendRow) string {
					var out []string
					for _, r := range rows {
						out = append(out, fmt.Sprintf("%s\t%s\t%s\t%d", r.Name, r.Owner, r.Region, r.Cost))
					}
					return strings.Join(out, "\n")
				},
				// 文案全给中文，顺带示范这些默认值都是宿主说得改的。
				Empty:   "这张账上还没有行",
				Loading: "正在取子",
				Failed:  "取这一枝失败了",
				Retry:   "再取一次",
				Expand:  "展开 %s", Collapse: "收起 %s",
				SelectAll: "全选这些行", ExpandAll: "展开或收起全部",
			})
	})
}

// devNode 是 TreeView 那段示例的一行。Name 兼作 key：整棵树上不重名，撞名会把选中、
// 展开与引导线一起带歪（件撞见就是当场拒掉）。
type devNode struct {
	Name string
	Kind string // 图标按它挑：行的字与图标归宿主，缩进、箭头与引导线归件
	Note string
	kids []devNode
}

// handDevGlyph 把 Kind 换成图标名。每一个都核过存在于 icon/svg——名字不在库里是装配期
// panic，示例页那一整轮遍历会连着红。
var handDevGlyph = map[string]string{
	"bus":  "usb",
	"port": "plug",
	"disk": "hard-drive",
	"dir":  "folder",
	"file": "file-text",
}

// handDevRoots 是这棵树的开局。三件事各示范一样：
//   - 「串口 → COM3 → 收发」有三层，祖先引导线才连得起来；
//   - 「COM4」的孩子不在本帧上，交回的是非 nil 的空切片——内核认的就是这一格：nil 是
//     叶子（不挂箭头），空切片是「还能再展开，眼下没带来」；
//   - 「归档」本帧带着孩子却合着，示范视图重装之后开合仍读宿主那一张集合。
var handDevRoots = []devNode{
	{Name: "串口", Kind: "bus", Note: "两根", kids: []devNode{
		{Name: "COM3", Kind: "port", Note: "115200 8N1", kids: []devNode{
			{Name: "收发", Kind: "file", Note: "TX 1.2 MB"},
			{Name: "计数", Kind: "file", Note: "RX 860 KB"},
		}},
		{Name: "COM4", Kind: "port", Note: "孩子要现取", kids: []devNode{}},
	}},
	{Name: "存储", Kind: "disk", Note: "两块", kids: []devNode{
		{Name: "C: 系统", Kind: "dir", Note: "已用 78%"},
		{Name: "D: 数据", Kind: "dir", Note: "合着的一枝", kids: []devNode{
			{Name: "归档分区", Kind: "file", Note: "上月快照"},
		}},
	}},
	{Name: "归档", Kind: "disk", Note: "本帧带着孩子", kids: []devNode{
		{Name: "冷备", Kind: "file", Note: "只读"},
	}},
}

// handDevLazy 是本帧没带着孩子的那几枝：key → 摊开那一刻才填上的孩子。示例当场答完，
// 不去碰墙钟——要的只是「宿主改过孩子的账之后，这一枝还会重新摊平」这条路走得通。
var handDevLazy = map[string][]devNode{
	"COM4": {
		{Name: "COM4 · 仪表", Kind: "file", Note: "9600 8N1"},
		{Name: "COM4 · 写保护", Kind: "file", Note: "只读"},
	},
}

// treeHand 是这段示例要宿主自己养的几样：哪几枝开着、光标在哪一行、COM4 的孩子取回
// 了没有，以及三条汇报最近各答了什么。件一律「集合与信号进、回调出」，这些数不放进
// 局部，点完就无从断言。
type treeHand struct {
	open     *ui.Set[string]
	chosen   *ui.Signal[string]
	kids     map[string][]devNode // 现取回来的那些，按 key 记
	rev      *ui.Signal[int]      // children 读它：账改了要有个信号让内核重走摊平
	noGuides bool
	folded   string
	picked   string
	sent     string
}

// treeSeed 拼开局状态，声明即拼好：示例页那一整轮遍历不会先重置，冷着画一棵树当场 panic。
func treeSeed() treeHand {
	return treeHand{
		open:   ui.NewSet[string]("串口", "COM3", "存储"),
		chosen: ui.NewSignal(""),
		kids:   map[string][]devNode{},
		rev:    ui.NewSignal(0),
	}
}

var handTree = treeSeed()

// resetTreeHand 把那份宿主状态收回开局：上一条检查点脏的开合、光标与取回来的孩子，
// 下一段不能当作开局。
func resetTreeHand() { handTree = treeSeed() }

// handDevKids 交回这一行本帧带着的孩子。读 rev 那一下是这条路唯一的把手：视图只装配
// 一轮，宿主在 Folded 里把孩子的账改了之后，内核只有再读到这个信号才会重走一遍摊平。
func handDevKids(n devNode) []devNode {
	handTree.rev.Get()
	if kids, ok := handTree.kids[n.Name]; ok {
		return kids
	}
	return n.kids
}

// handDevFold 是懒树的那根把手：开合本身住在宿主的集合里，但「孩子还没带来」只有宿主
// 知道，所以开一枝就在那一刻把账填上、把 rev 推一格。合上不动账——下一次摊开还是这些
// 孩子，这正是「开合的状态住在外头」要换来的东西。
func handDevFold(key string, open bool) {
	handTree.folded = fmt.Sprintf("%s=%t", key, open)
	if !open {
		return
	}
	kids, ok := handDevLazy[key]
	if !ok {
		return
	}
	if _, filled := handTree.kids[key]; filled {
		return
	}
	handTree.kids[key] = kids
	handTree.rev.Set(handTree.rev.Peek() + 1)
}

// handDevRow 画箭头之后的那一截：件把缩进、箭头、引导线、开合与键盘都接好了，这里
// 只管写这一行的字与图标。名字吃满剩下的宽度、那句补充靠右：行高是件钉住的，这里
// 再塞会撑高的东西，引导线量的那一下就对不上了。
func handDevRow(n devNode, _ ui.TreeRow) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		ui.Icon(icon.Must(handDevGlyph[n.Kind])).Style(style.Width(16), style.Height(16), style.NoShrink(true),
			style.TextColor(style.Palette.TextMuted))
		ui.Text(n.Name).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
		kit.Muted(n.Note)
	})
}

// handTreeView 画出这棵树。只有手写示例摆得出来的是那三件事：真有三层的数据（引导线）、
// 一个孩子要现取的枝（Folded 那根把手），以及把引导线关掉再看一眼那条选项通路。
func handTreeView(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Gap(t.Space(2))).Children(func() {
		handToggle(a, "去掉引导线", handTree.noGuides, func() { handTree.noGuides = !handTree.noGuides })
		data.TreeView("设备树", handDevRoots, func(n devNode) string { return n.Name },
			handDevKids, handDevRow, data.TreeViewOptions[devNode, string]{
				Expanded: handTree.open,
				Chosen:   handTree.chosen,
				RowLabel: func(n devNode) string { return n.Name },
				NoGuides: handTree.noGuides,
				Fill:     true,
				Empty:    "这棵树上还没有行",
				Expand:   "展开 %s", Collapse: "收起 %s",
				Folded:    handDevFold,
				Picked:    func(key string) { handTree.picked = key },
				Submitted: func(key string) { handTree.sent = key },
			})
	})
}
