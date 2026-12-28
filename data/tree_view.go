package data

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeViewOptions 用于配置 TreeView。
type TreeViewOptions[Item any, Key comparable] struct {
	// Expanded 必给：摊开着的那些枝的 key 住在宿主手里，换页回来才认得原样。
	// 件不另存一张表——内核认的就是这张 Set，宿主要「整枝打开」直接往里写就行。
	Expanded *ui.Set[Key]
	// RowLabel 必给：给一行一个名字，行本身靠它说话，读屏与打字跳转都读这个名字。
	RowLabel func(Item) string
	// Chosen 是光标所在的那一行。给 nil 件也自持一个：原生只在「这列表会选东西」
	// 时才认左右键，不留神就做成一棵键盘折不动的树。
	Chosen *ui.Signal[Key]
	// Indent 是每深一层的缩进；零则用主题的四级空，与原生默认的 16 DIP 同数。
	Indent float32
	// RowHeight 定行高；零则用主题的八级空。引导线要在本行中线收口，所以行得有个
	// 知道的高——随内容伸缩的行会让线头断在文字中间。
	RowHeight float32
	// Fill 吃满父布局的高度，让行有可滚动的盒子。
	Fill bool
	// Height 限定整棵树的高度；零则随行数收拢。
	Height float32
	// Empty 是一行都没有时那句文案：「未找到」与「从未写入」是两类信息，归宿主说。
	Empty string
	// NoGuides 收掉祖先引导线，只留缩进。几十行挤一屏的紧凑树，线比空白更占地方。
	NoGuides bool
	// NoMove 让行在开合时直接跳位。存反一格是故意的：滑过去才是给人的那一个答案。
	NoMove bool
	// KeepAccent 让选中行保持 accent，无论键盘在谁——与 Tree、VirtualList 同义。
	// 旁侧编辑器占着键盘时须开，否则选中行退回灰色。
	KeepAccent bool
	// Expand 是合着的那一行上箭头的无障碍名模板，%s 填这一行的名字；Collapse 是
	// 摊开着那一行的，与它成对。一列都叫「展开」的按钮对读屏等于没有名字，所以
	// 这里跟 Tree、TreeGrid 同一口径，行名由 RowLabel 说。原生另外把
	// AccessExpanded 挂在行上，行也带着 RowLabel 的名，箭头这层是把动作说清楚。
	Expand   string
	Collapse string
	// Folded 汇报每一次开合：箭头、左右键、修饰键的整枝，以及宿主自己写进 Expanded
	// 的那一下，都算。懒交出孩子的宿主靠它重新摊平——只装配一次的视图认不出集合变了。
	Folded func(key Key, open bool)
	// Picked 在光标落到一行后回调。
	Picked func(key Key)
	// Submitted 在回车或双击一行时回调。原生不替宿主分辨文件夹与叶子（在树眼里它们
	// 只是有没有孩子的行），要区分就在回调里问自己的 children。
	Submitted func(key Key)
	// Menu 返回行的上下文菜单：副击在行处打开，菜单键对光标行同样有效。
	// 没有可给的项就交 nil，别画一个空菜单。
	Menu func(key Key) func(m *ui.Menu)
}

// treeBook 记下内核不肯交给外界的三件事：一行是谁的孩子、一个 key 对应哪个 item、
// 以及这一枝摊开时最后可见的是哪一行。原生只把 Depth、Expanded、HasChildren 交到
// 外界，摊平的那一列是它自己吃的，而引导线要按层问「这根线下面还有没有同一枝」，
// 这句话在外界只能自己算。
//
// 账是包在宿主的 roots 与 children 上顺手记的：内核在算行区那一趟里会走到每一个
// 可见行，所以行挂上时账已经齐了。同一个 key 每次记的都是同一个值，多算一遍不改答案。
type treeBook[Item any, Key comparable] struct {
	key    func(Item) Key
	raw    func(Item) []Item // 宿主的 children，绕开记账，只为往下走最后一格
	open   *ui.Set[Key]
	parent map[Key]Key
	item   map[Key]Item
}

// top 把宿主的根行包一层再递给内核：换根就是换一棵树，上一轮的父链留着只会给
// 引导线编出根本不存在的祖先，所以整张清掉重记。
func (b *treeBook[Item, Key]) top(read func() []Item) func() []Item {
	return func() []Item {
		clear(b.parent)
		clear(b.item)
		cs := read()
		seen := make(map[Key]bool, len(cs))
		for _, it := range cs {
			k := b.key(it)
			if seen[k] {
				panic(fmt.Sprintf("data: TreeView has two root rows keyed %v", k))
			}
			seen[k] = true
			b.item[k] = it
		}
		return cs
	}
}

// kids 是递给内核的那个 children：原样交回宿主的答案——nil 是「没有孩子」，
// 空切片才是「有个空文件夹」——顺手把父亲与孩子记进账。撞见同一个 key 挂在两个
// 父亲下面就是重名：内核按 key 认行，两行同名会把选中、展开与引导线一起带歪。
func (b *treeBook[Item, Key]) kids(it Item) []Item {
	cs := b.raw(it)
	if cs == nil {
		return nil
	}
	p := b.key(it)
	for _, c := range cs {
		k := b.key(c)
		if at, ok := b.parent[k]; ok && at != p {
			panic(fmt.Sprintf("data: TreeView keys rows once each, %v is a child of both %v and %v", k, at, p))
		}
		b.parent[k] = p
		if _, ok := b.item[k]; !ok {
			b.item[k] = c
		}
	}
	return cs
}

// chainOf 从一行往上爬到根，交回它的祖先 key，从最上面那层数起，长度就是深度。
// 父链在半路断了（数据在件外被换过）就爬到断处为止：交出去的是残缺的一截，画出来
// 的线短几层，比把线画到别人的格子上好。
func (b *treeBook[Item, Key]) chainOf(k Key) []Key {
	var out []Key
	for {
		p, ok := b.parent[k]
		if !ok {
			return out
		}
		out = append(out, p)
		k = p
	}
}

// holds 交回引导线要的那句判断：第 d 层的祖先在这一行之后还有没有可见内容。
// Tree 手里有摊平的列，问「下一行有多深」就行；这里问的是同一件事的另一种说法——
// 顺着最后一个孩子往下走，走到不再摊开的那一格，看它是不是本行。开合读在集合上，
// treeGuides 把这句话包进 style.Dynamic：Has 一读就订阅那一个 key，集合一改线自己改长短，
// 不必重建行（行按 key 复用，不重建是这件的卖点）。祖先的 item 不在账上时按「还有内容」
// 答：画满一根线比画一根断头线安全。
func (b *treeBook[Item, Key]) holds(k Key, chain []Key) func(d int) bool {
	return func(d int) bool {
		anc, ok := b.item[chain[d]]
		if !ok {
			return true
		}
		for {
			at := b.key(anc)
			kids := b.raw(anc)
			if len(kids) == 0 || !b.open.Has(at) {
				return at != k
			}
			anc = kids[len(kids)-1]
		}
	}
}

// TreeView 是一棵能滚到一百万行的树：行交给原生 ui.Tree 按 key 建，只建视口里那些，
// 所以折叠不是重建整列，而是行滑到自己的新位置——这正是 Tree 做不到的那一条（Tree
// 每次开合都在 ui.Dynamic 里重建摊平的那一列，行身份是行号，移动动画无从追踪）。
//
// 两者的分工说清：Tree 收宿主摊好的一列 Item，带拖放、行尾内容、计数与前导图标，
// 是选择器与文件浏览器那一类「宿主已经知道全部」的树；TreeView 收 roots 加一条
// children 解析器，孩子由内核按展开状态现取，深度与父链归内核，适合只知道自己
// 还能再展开的懒树。要拖放仍用 Tree。
//
// roots 可以是切片，也可以是函数、信号、memo 或异步给出的切片——与原生 ui.Tree 收的
// 同一份 ListValue，换根不必重挂整件。key 给一行一个身份，须整棵树唯一（件在同层
// 撞见两个同名 key 会直接拒掉）。children 交回这一行本帧带着的孩子：nil 是「它没孩子」，
// 空切片才是「它是个空文件夹」，写反了叶子会挂上一支永远转不完的箭头。row 画箭头之后
// 的内容，拿到的 ui.TreeRow 就是原生的那一份——缩进、箭头、开合与键盘都由件接好了，
// 宿主只管写这一行的字与图标。
//
// 线画在祖先那格箭头的中心：缩进、箭头格与横向内衬都是件自己定的数，所以 TreeGrid
// 与 Tree 那套引导线画法在这里原样成立——本行是这一枝的最后一行时线在中线收口、
// 补一横接进箭头，光标走在哪一枝上就提亮哪一枝。
func TreeView[Item any, Key comparable, V ui.ListValue[Item]](label string, roots V, key func(Item) Key,
	children func(Item) []Item, row func(item Item, r ui.TreeRow), o TreeViewOptions[Item, Key]) ui.Element {
	c := ui.Current()
	if label == "" || key == nil || children == nil || row == nil {
		panic(fmt.Sprintf("data: TreeView %q needs a label, a key, children and rows", label))
	}
	if o.Expanded == nil {
		panic(fmt.Sprintf("data: TreeView %q needs a set of open rows", label))
	}
	if o.RowLabel == nil {
		panic(fmt.Sprintf("data: TreeView %q names rows for assistive technology, so it needs RowLabel", label))
	}
	def(&o.Empty, "No rows")
	def(&o.Expand, "Expand %s")
	def(&o.Collapse, "Collapse %s")
	t := ui.Untrack(c.Theme)
	indent := o.Indent
	if indent == 0 {
		indent = t.Space(4)
	}
	rowH := o.RowHeight
	if rowH == 0 {
		rowH = t.Space(8)
	}
	// padX 是行横向内衬：件自己钉一个数，而不是沿用原生行样式里写死的那一份，
	// 因为引导线要量出「第一层竖线之前已经垫掉多少」，那个数不能是别人家的常数。
	padX := t.Space(2)
	geom := treeGeom{indent: indent, slot: indent, left: padX, mid: rowH / 2, full: rowH}
	book := &treeBook[Item, Key]{key: key, raw: children, open: o.Expanded, parent: map[Key]Key{}, item: map[Key]Item{}}
	root := frame(label)
	// 三个数说清树有多高：吃满父布局、钉死一个高，或者随行数收拢。
	filled := o.Fill
	if filled {
		root.Style(style.Grow(1), style.MinHeight(0))
	} else if o.Height > 0 {
		root.Style(style.Height(o.Height))
	}
	read := listValueRoots[Item, V](roots)
	root.Children(func() {
		chosen := o.Chosen
		if chosen == nil {
			chosen = ui.NewSignal(*new(Key))
		}
		tree := ui.Tree(book.top(read), key, book.kids, func(it Item, tr ui.TreeRow) {
			// 祖先引导线先铺：ZIndex(-1) 让它排在兄弟之下，本行的箭头与字永远盖在上面，
			// 所以线画在这一行的哪个位置都不必抢装配顺序。
			if chain := book.chainOf(key(it)); len(chain) > 0 {
				treeGuides(geom, chain, book.holds(key(it), chain), chosen.Get, book.chainOf)
			}
			// 缩进与箭头画在这一行里，而不是 Prefix 那一趟：内核的 TreeRow 只报 Depth、
			// Expanded、HasChildren，交不出本行的 item，而箭头得按「Expand <行名>」报名
			// （与 Tree、TreeGrid 同一口径），名字只有这里拿得到。行名要在这时候抄成常量——
			// Label 给的函数在建行那一刻求值一次，之后只随它读到的信号重算（beta.15
			// ui/engine.go 的 bindString），普通 Go 变量里换掉的名字响应系统看不见；
			// 而「摊开着没有」仍是现读的，折下去箭头就得改口。
			name := o.RowLabel(it)
			// 内核把缩进与箭头包进一个不带 gap 的行（beta.15 ui/tree.go 的 start），为的是
			// 躲开行自己那道 Gap：自己画就得照它包一次，不然箭头被推开半格，
			// 引导线量的「祖先那一格箭头的中心」也就对不上了。
			ui.Row().Style(style.NoShrink(true)).Children(func() {
				if d := tr.Depth(); d > 0 {
					ui.Box().Style(style.Width(float32(d)*indent), style.NoShrink(true))
				}
				// Arrow 交回的还是内核那一格，所以修饰键整枝开合与 AccessExpanded 一点没丢。
				// 叶子那一格是空盒、不吃点击，也得占着一个缩进位，本层的字才与同层的齐。
				arr := tr.Arrow().Style(style.Width(geom.slot), style.Height(geom.slot), style.NoShrink(true),
					style.Align(style.Center), style.Justify(style.Center))
				if tr.HasChildren() {
					// 名字只给能开的行：在无障碍树里摆一个按不动的「展开」不如没有。
					arr.Label(func() string {
						word := o.Expand
						if tr.Expanded() {
							word = o.Collapse
						}
						// 用 ReplaceAll 而不是 Sprintf：宿主只给一个不带 %s 的词时，
						// Sprintf 会往名字里填进一句 %!(NOVERB)。
						return strings.ReplaceAll(word, "%s", name)
					})
					arr.Children(func() { chevron(tr.Expanded) })
				}
			})
			// 菜单挂在行上而非行内子件：菜单键是向列表的光标行索取菜单的。
			if o.Menu != nil {
				if build := o.Menu(key(it)); build != nil {
					tr.Element().ContextMenu(build)
				}
			}
			row(it, tr)
		}).Indent(indent).Prefix(func(tr ui.TreeRow) {
			// 这一趟是空的，要的是内核那一步不再发生：start() 一见 prefix 非 nil 就只调它，
			// 不再替这一行画那支写死 16 DIP 的箭头与缩进——那一格由行函数自己画。行的 gap
			// 与内衬本来就是下面 RowStyle 钉的（它排在最后，盖过 Prefix 顺手改的那一份）。
		})
		tree.Expanded(o.Expanded)
		tree.Select(chosen)
		tree.RowLabel(o.RowLabel)
		tree.RowHeight(rowH)
		// 挂了 Prefix 的行只剩内核给的 Padding(0, 6, 0, 0)：左内衬与上下都没了，
		// 件要的 padX 与格与格之间那道缝得在这里钉回去。
		tree.RowStyle(style.Of(style.Gap(t.Space(1)), style.Padding(0, padX)))
		if !o.NoMove {
			// 行按身份追踪才滑得起来：内核建的列表以 key 记行，折叠时同一行只是挪位，
			// 不像 Tree 那样重建整列。
			tree.MoveAnimation(ui.Smooth)
		}
		if o.KeepAccent {
			tree.KeepAccent()
		}
		if o.Submitted != nil {
			tree.OnActivate(func(it Item) {
				kit.Log("TreeView", "submitted", "key", key(it))
				o.Submitted(key(it))
			})
		}
		// 一行一个无障碍名：原生按 RowLabel 给行记名，件不再往行上补角色与层级——
		// RoleTreeItem、level 与 expandable 都是内核自己挂的。
		tree.Label(label)
		if filled {
			tree.Style(style.Grow(1), style.MinHeight(0))
		}
		// 空态在树之后另起一行：没有根行时内核那一列本来就是空的。根行可以是信号，
		// 所以这句话留在绑定里——装配时读一次，之后换成零根也不会说。
		ui.Show(func() bool { return len(read()) == 0 }, func() {
			kit.Muted(o.Empty).Style(style.Padding(t.Space(3)))
		})
		kit.WhenMoved(chosen.Get, func(k, _ Key) {
			sound.Play(sound.Select)
			kit.Log("TreeView", "picked", "key", k)
			if o.Picked != nil {
				o.Picked(k)
			}
		})
		if o.Folded != nil {
			// 展开的集合没有版本信号可 watch（只有 Keys 跟着整集走），所以对账：这一趟
			// 的 key 集与上一趟比，多出来的算开、少掉的算合。Watch 头一趟也跑 apply，
			// 而 prev 是零值——那时报出去的是「一上屏每枝都开了一次」，宿主若据此去取
			// 孩子就凭空多跑一趟，所以第一趟只把账抄下不报。
			var was []Key
			first := true
			ui.WatchFunc(func() []Key { return o.Expanded.Keys() }, func(now, _ []Key) {
				prev := was
				was = slices.Clone(now)
				if first {
					first = false
					return
				}
				for _, k := range now {
					if !slices.Contains(prev, k) {
						sound.Play(sound.Toggle)
						kit.Log("TreeView", "folded", "key", k, "open", true)
						o.Folded(k, true)
					}
				}
				for _, k := range prev {
					if !slices.Contains(now, k) {
						sound.Play(sound.Toggle)
						kit.Log("TreeView", "folded", "key", k, "open", false)
						o.Folded(k, false)
					}
				}
			}, slices.Equal)
		}
		// Key 挂在这一列上：宿主改父布局重装时，没有名字的树会被拆掉，滚过的位置回顶。
		// 必须在链式配置之后调——Key 交回的是 Element，不再带着 Tree 的方法。
		tree.Key(label)
	})
	return root
}
