package data

import (
	"context"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// treeGridCheckID 是勾选列自己的 ID。它不在宿主给的 cols 里，也不过头条的校验，
// 所以宿主不得拿这个名字占一列，否则两份宽度与列位会挤进同一条记录。
const treeGridCheckID = "data.tree-grid.check"

// TreeGridCell 是本行这一帧的状态，递给宿主画格子的回调。件把层级、勾选与懒加载
// 都记在自己账上，宿主要在一格里写「取子中就多一个旋转框」就得能从它问。
//
// 四个都是函数而不是 bool：视图只装配一轮，只有把它们读进绑定（ui.Show、
// style.Dynamic）那一格才会随展开与取子的结果重画；装配时读一次就定死了。
type TreeGridCell struct {
	// Expanded 说这一行现在摊开着。
	Expanded func() bool
	// HasChildren 说这一行还有没有孩子：本帧带着的、宿主说了的（HasKids）、
	// 以及刚取回来的，都算。
	HasChildren func() bool
	// Loading 说这一行的孩子正在别的 goroutine 里取。
	Loading func() bool
	// LoadError 说上一次取这一行的孩子失败了，行区已经给了重试那一下。
	LoadError func() bool
}

// TreeGridOptions 用于配置 TreeGrid。
type TreeGridOptions[Item any, Key comparable] struct {
	// Empty 是无行时表头下的文案。
	Empty string
	// Loading 是「正在取子」那一行的文案，同时是旋转框的无障碍名。
	Loading string
	// Failed 是取子失败那一行的文案。
	Failed string
	// Retry 是失败那一行上按钮的文字。
	Retry string
	// SelectAll 是表头那颗全选框的无障碍名。
	SelectAll string
	// ExpandAll 是表头那颗折叠全部按钮的无障碍名。
	ExpandAll string
	// Expand 是合着的那一行上箭头的无障碍名模板，%s 填这一行的标签。
	Expand string
	// Collapse 是摊开着的那一行上箭头的名，与 Expand 成对：开着却还说「展开拓扑」
	// 的按钮在骗读屏的人，也在骗鼠标悬停去看提示的人。
	Collapse string
	// Fill 吃满父布局的高度，让行有可滚动的盒子。
	Fill bool
	// Height 限定行区高度；零则随内容收拢。
	Height float32
	// RowHeight 定行高；零则按行内容测高。
	RowHeight float32
	// KeepBars 让横竖滚动条常驻，条留着才有人知道还能拖。
	KeepBars bool
	// Grid 是单元格之间画不画细线，零值即画。
	Grid GridMode
	// Indent 是每深一层的缩进；零则用主题的四级空。
	Indent float32
	// Expanded 必给：哪些枝摊开着住在宿主手里，换页回来才认得原样。
	Expanded *ui.Set[Key]
	// Selected 非 nil 才在最左边前插一列三态勾选框。
	Selected *ui.Set[Key]
	// RowLabel 给一行一个无障碍名：勾选框、折叠箭头与行本身都靠它说话，所以必给。
	RowLabel func(item Item) string
	// Sort 是表头点击写入的排序，宿主也可自行设置。件按它排同层兄弟。
	Sort *ui.SortOrder
	// Compare 按列 ID 比较同层兄弟。有列 Sortable 而没给它会被拒。
	Compare func(col string, a, b Item) int
	// Columns 存用户拖出来的列序与列宽。不给则件自持一份，重挂就丢。
	Columns *ui.Signal[ui.TableLayout]
	// HasKids 说一行还有没有孩子，用于 children 交回 nil 的那些：
	// 懒加载的宿主常常只知道自己「还能再展开」，并不带着整枝。
	HasKids func(item Item) bool
	// Load 在别的 goroutine 里取一枝的孩子。ctx 在折叠与件销毁时取消，
	// 所以迟到又作废的答案不会被画出来。
	Load func(ctx context.Context, key Key) ([]Item, error)
	// Loaded 汇报一次取子的结果，err 非 nil 即失败。
	Loaded func(key Key, err error)
	// Picked 在光标落到一行后回调。
	Picked func(key Key)
	// Sorted 在排序改了之后回调——表头点出来的与宿主自己写进 Sort 的都算。
	Sorted func()
	// Submitted 在 Enter 或双击一行时回调。
	Submitted func(key Key)
	// Folded 汇报箭头的每一次转动，包括键盘与「折叠全部」那一下。
	Folded func(key Key, open bool)
	// Checked 在勾选改动后回调。
	Checked func()
	// CopyText 把当前勾着的行抄成一段文字，交给 Cmd 或 Ctrl 加 C 写进剪贴板。
	CopyText func(items []Item) string
	// ShowFooter 在行区下面加一条汇总：勾着的行由 Summary 说，另配一颗清空按钮。
	// 它要求 Selected 与 Summary 都给：没有可勾的一列，这句话就没主语。
	ShowFooter bool
	// Summary 把当前按屏幕顺序勾着的那些 key 说成一句话。空选择时它给的那句
	// 就是提示，所以上屏的那几行一个没勾也得答得出东西来。
	Summary func(keys []Key) string
	// Reset 是页脚那颗清空按钮的文字，同时是它的无障碍名。
	Reset string
}

// TreeGrid 是一张带层级的表：列交给内核 ui.Table（拖宽、排、横滚与虚拟化都是它的），
// 件把层级、三态勾选与懒加载接上去。
//
// roots 是根行，可以是切片，也可以是函数、信号、memo 或异步给出的切片——与内核
// ui.Table 收的同一份 ListValue：换根不必重挂整件，行区在绑定里现读。
// key 给一行一个身份，children 交回这一行本帧带着的孩子：返回 nil 是「我没带，
// 去问 Load」，返回空切片才是「确认它是叶子」。cell 画宿主给的第 col 列，
// 下标按 cols 数——勾选列不在 cols 里，前插那一份由件自己做，宿主的列序不受影响；
// ctx 是本行这一帧的展开、有无孩子、取子中与取子失败，要在一格里写「取子中换个脸」
// 就读它，记得读进绑定而不是装配时取一次。
//
// 排序只动同层兄弟，孩子的相对位置跟着 Compare 走。勾选是级联的：勾父即勾其下
// 已知的所有孩子，孩子全勾了父行才算勾上，半勾显减号；折叠着的枝只要孩子还认得，
// 账就照算。
//
// 键盘与 Tree 同一口径：左右折叠或展开光标那一行，上下与翻页仍归列表，
// 空格勾一行，Cmd 或 Ctrl 加 C 抄走勾着的。光标本身不外露，要听它移动就用 Picked。
//
// 展开整棵树会一次点着许多分支，取子最多同时跑四趟，其余排队并照旧显「正在取」。
func TreeGrid[Item any, Key comparable, V ui.ListValue[Item]](label string, roots V, key func(Item) Key,
	children func(Item) []Item, cols []ui.TableColumn, cell func(item Item, col int, ctx TreeGridCell),
	o TreeGridOptions[Item, Key]) ui.Element {
	c := ui.Current()
	if label == "" || key == nil || children == nil || cell == nil {
		panic(fmt.Sprintf("data: TreeGrid %q needs a label, a key, children and cells", label))
	}
	headings("TreeGrid", label, cols)
	// 内核按「ID 缺其则用 Title」给列记宽与记位，所以占名要按同一个算法问。
	for _, col := range cols {
		if id := col.ID; id != "" && id != treeGridCheckID {
			continue
		}
		if col.ID == treeGridCheckID || col.Title == treeGridCheckID {
			panic(fmt.Sprintf("data: TreeGrid %q keeps %q for its own check column", label, treeGridCheckID))
		}
	}
	if o.Expanded == nil {
		panic(fmt.Sprintf("data: TreeGrid %q needs a set of open rows", label))
	}
	if o.RowLabel == nil {
		panic(fmt.Sprintf("data: TreeGrid %q folds and checks rows, so every row needs a label", label))
	}
	if o.ShowFooter && (o.Selected == nil || o.Summary == nil) {
		// 页脚那句说的是「勾着的行」：没有可勾的一列或没人答这句话，画出来是个空条。
		panic(fmt.Sprintf("data: TreeGrid %q shows a footer, so it needs a selection set and a Summary", label))
	}
	if o.Compare == nil {
		for _, col := range cols {
			if col.Sortable {
				panic(fmt.Sprintf("data: TreeGrid %q sorts by %q, so it needs Compare", label, col.Title))
			}
		}
	}
	def(&o.Empty, "No rows")
	def(&o.Loading, "Loading")
	def(&o.Failed, "Could not load children")
	def(&o.Retry, "Retry")
	def(&o.SelectAll, "Select all rows")
	def(&o.ExpandAll, "Expand or collapse all rows")
	def(&o.Expand, "Expand %s")
	def(&o.Collapse, "Collapse %s")
	def(&o.Reset, "Reset selection")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	// 三个数说清表有多高：吃满父布局、钉死一个高，或者随行数收拢。
	filled := o.Fill
	if filled {
		root.Style(style.Grow(1), style.MinHeight(0))
	} else if o.Height > 0 {
		root.Style(style.Height(o.Height))
	}
	root.Children(func() {
		var sort *ui.Signal[ui.SortOrder]
		if o.Sort != nil {
			// 排序住在宿主的指针里，而视图只装配一轮：映成信号，箭头与行才跟得上。
			sort = host(o.Sort)
		} else {
			sort = ui.NewSignal(ui.SortOrder{})
		}
		m := newTreeGridModel(c, treeGridRoots[Item, V](roots), key, children, sort, o)
		cols2, offset := cols, 0
		if o.Selected != nil {
			// 勾选列是一颗前插的幻影列：定宽、钉住、不给标题，宿主那几列的下标
			// 由 offset 平移回来，所以 cols 与 cell 都保持原样。
			cols2 = append([]ui.TableColumn{{
				ID: treeGridCheckID, Width: checkColWidth(t), Align: style.Center, Fixed: true,
			}}, cols...)
			offset = 1
		}
		layout := o.Columns
		if layout == nil {
			// 没给就自持一份：内核每轮装配都重建 tableCore，没有它拖完松手就回原样。
			// TableLayout 带着切片与表，== 比不了，所以得把 Equal 递给信号。
			layout = ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
		}
		// Options 只留模型那一份：视图与账本问的是同一批字段与同一批回调，
		// 再抄一份就等于给宿主留了两个能改坏的地方。
		v := &treeGridView[Item, Key]{
			m: m, o: &m.o, c: c, t: t, cell: cell, cols: cols2, offset: offset,
			root: root, filled: filled, grid: o.Grid == GridLines,
			indent: o.Indent, slot: t.Space(6), cur: ui.NewSignal(treeGridSpot[Key]{}),
		}
		if v.indent == 0 {
			v.indent = t.Space(6)
		}
		// 引导线在本行中线收口：定高的表按宿主给的行高折半，没定高就用内核的默认行高。
		if o.RowHeight > 0 {
			v.mid = o.RowHeight / 2
		} else {
			v.mid = t.Space(4)
		}
		list := ui.Table(ui.NewMemoFunc(m.rows, sameLines), func(l treeGridLine[Item, Key]) treeGridSpot[Key] {
			return treeGridSpot[Key]{key: l.key, kind: l.kind}
		}, cols2, func(l treeGridLine[Item, Key], col int) { v.paint(l, col) })
		// 表头那两颗按钮要伸进内核建好的格子里，所以紧跟在 ui.Table 之后调。
		list.HeaderCell(v.header)
		list.Select(v.cur)
		list.RowLabel(v.name)
		// 可排序的表头只往 Sort 递给它的那份信号里写：不接上，点一下什么也不会发生。
		list.Sort(sort)
		if filled {
			list.Style(style.Grow(1), style.MinHeight(0))
		}
		if o.RowHeight > 0 {
			list.RowHeight(o.RowHeight)
		}
		if o.KeepBars {
			list.KeepScrollbars(true)
		}
		list.Columns(layout)
		if o.Submitted != nil {
			list.OnActivate(func(l treeGridLine[Item, Key]) {
				if l.kind == treeGridRow {
					o.Submitted(l.key)
				}
			})
		}
		// 空表仍画表头：列宽与列位是宿主刚拖出来的，没行也不该整块不见。根行可能是
		// 信号，所以这句话留在绑定里——装配时读一次，之后换成零行也不会说。
		ui.Show(func() bool { return len(m.read()) == 0 }, func() {
			kit.Muted(o.Empty).Style(style.Padding(t.Space(3)))
		})
		// 折叠与勾选都改的是行区，列宽与列位由内核上报，两处都只要重画一次。
		list.OnChange(func() { root.SetChanged() })
		list.Rows.OnKey(v.keys)
		// 排序既可能由表头点出来，也可能由宿主写进 Sort：镜像把两边接成同一个数，
		// 所以这一处汇报盖得住两种来路。WhenMoved 跳过装配那一帧，免得把零值当成改动。
		kit.WhenMoved(sort.Get, func(v, _ ui.SortOrder) {
			sound.Play(sound.Tick)
			kit.Log("TreeGrid", "sorted", "order", turned(v))
			root.SetChanged()
			if o.Sorted != nil {
				o.Sorted()
			}
		})
		kit.WhenMoved(v.cur.Get, func(spot, was treeGridSpot[Key]) {
			if spot.kind != treeGridRow || spot == was {
				return
			}
			sound.Play(sound.Select)
			kit.Log("TreeGrid", "picked", "depth", m.dep[spot.key], "open", o.Expanded.PeekHas(spot.key))
			root.SetChanged()
			if o.Picked != nil {
				o.Picked(spot.key)
			}
		})
		if o.ShowFooter {
			// 页脚排在表格之后：外壳是一根 Column，它天然落在行区下面、边框里面。
			v.footer()
		}
	})
	return root
}

// treeGridRoots 把 ListValue 的根行收成一条「现在读一次」的函数。内核那份 bindItems
// 没导出，而且它是把值推给 setter；本件要的是在行 memo 里读、读了就记账，
// 所以五个分支都交 .Get（切片那一条没有可跟的数，原样返回）。
func treeGridRoots[Item any, V ui.ListValue[Item]](v V) func() []Item {
	switch x := any(v).(type) {
	case []Item:
		return func() []Item { return x }
	case func() []Item:
		return x
	case *ui.Signal[[]Item]:
		return x.Get
	case *ui.Memo[[]Item]:
		return x.Get
	case *ui.Async[[]Item]:
		return x.Get
	}
	return func() []Item { return nil }
}

// checkColWidth 是勾选列的宽：一颗三态框加两侧内衬，不给它剩余空间的话，
// 列宽会跟着别的列一起分，框就歪在格子里。
func checkColWidth(t *ui.Theme) float32 {
	return t.Space(4) + t.Space(6)
}
