package data

import (
	"context"
	"slices"

	"github.com/egoist/mygo/ui"
)

// treeGridKind 是一行的身份：宿主的行，还是挂在父行下面的「正在取子」与「没取到」。
type treeGridKind uint8

const (
	// treeGridNone 是「光标不在任何行上」：spot 的零值，所以光标信号起手就没选。
	treeGridNone treeGridKind = iota
	treeGridRow
	treeGridBusy
	treeGridFault
)

// treeGridSpot 是行的身份键。同一 key 的数据行与它的加载行不能共用身份，
// 否则摊平重建时内核会以为那两行是同一行，光标与动画都会串到别处。
type treeGridSpot[Key comparable] struct {
	key  Key
	kind treeGridKind
}

// treeGridLine 是展开后可见的一行：item、深度与身份。
type treeGridLine[Item any, Key comparable] struct {
	item  Item
	key   Key
	depth int
	kind  treeGridKind
}

// sameLines 比较两次摊平：只比身份序列。行内容随 item 走，而 item 在件里是静态的，
// 值变了宿主会换 key 重挂整件，不需要 memo 为字段变化重画。
func sameLines[Item any, Key comparable](a, b []treeGridLine[Item, Key]) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].key != b[i].key || a[i].kind != b[i].kind {
			return false
		}
	}
	return true
}

// treeGridModel 是行区的那本账：谁摊开了、谁的孩子取回来了、
// 谁勾了以及当前该画哪些行。它不碰元素，视图那边只读它算出的行。
type treeGridModel[Item any, Key comparable] struct {
	o        TreeGridOptions[Item, Key]
	c        *ui.Context
	read     func() []Item
	roots    []Item
	key      func(Item) Key
	children func(Item) []Item
	sort     *ui.Signal[ui.SortOrder]

	lines  []treeGridLine[Item, Key]
	all    []Key
	every  []Key
	child  map[Key][]Key
	parent map[Key]Key
	dep    map[Key]int
	open   []Key
	kids   map[Key][]Item
	state  map[Key]treeGridFetch
	cancel map[Key]context.CancelFunc
	// req 记每个 key 在途那一趟的号。答案落回主线程时只认同号的那一趟：宿主不取消
	// 时，被顶掉的那趟会拿着旧账回来，把正在跑的这一趟连同它的孩子一起换掉。
	req map[Key]int
	seq int
	// queue 是排上了队还没起跑的分支，going 是真在跑的那几趟。两者加起来才是
	// 「在途」：折叠掉的分支要从队里摘出去，否则它会在一趟没人要的取子里起跑。
	queue []Key
	going int
	// ver 是懒加载的代次。孩子在别的 goroutine 里取，答案落回主线程时只 bump
	// 这一个数，读它的行 memo 便跟着重算——map 本身不是响应式的。
	ver   *ui.Signal[int]
	alive bool
}

// newTreeGridModel 建账本。expanded 与 selected 是宿主给的集合，模型直接持有，
// 所以宿主在别处改它们，行区下一帧就跟着变。c 是装配那一轮的环境：
// 孩子在别的 goroutine 里取，答案只能靠它的 Post 送回主线程，
// 不能等到绘制轮到的时候再现拿（那时候已经没有上下文了）。
func newTreeGridModel[Item any, Key comparable](c *ui.Context, read func() []Item, key func(Item) Key,
	children func(Item) []Item, sort *ui.Signal[ui.SortOrder], o TreeGridOptions[Item, Key]) *treeGridModel[Item, Key] {
	m := &treeGridModel[Item, Key]{
		o: o, c: c, read: read, key: key, children: children, sort: sort,
		child: map[Key][]Key{}, kids: map[Key][]Item{},
		parent: map[Key]Key{}, dep: map[Key]int{},
		state: map[Key]treeGridFetch{}, cancel: map[Key]context.CancelFunc{},
		req: map[Key]int{}, ver: ui.NewSignal(0), alive: true,
	}
	ui.OnCleanup(func() {
		m.alive = false
		m.queue = nil
		for k, cf := range m.cancel {
			cf()
			delete(m.cancel, k)
		}
	})
	return m
}

// rows 是本帧该画的行，交进行 memo。它读三样：每个可见 key 的展开状态、
// 排序、以及懒加载代次——折叠、换排序与「孩子在别处取回来了」都只能靠这三样叫醒它。
func (m *treeGridModel[Item, Key]) rows() []treeGridLine[Item, Key] {
	_ = m.ver.Get()
	// 根行是现读的：宿主给的是信号或 memo 时，根换了这一趟摊平就得跟着重算，
	// 所以读它必须发生在 memo 里而不是装配那一轮。
	m.roots = m.read()
	var order ui.SortOrder
	if m.sort != nil {
		order = m.sort.Get()
	}
	// 每次重建都交一份新的切片出去：行 memo 拿它跟上一次比，两头指着同一个
	// 数组的话，比出来的永远是「没变」，折叠与勾选就再也画不出来。
	m.lines = nil
	m.all = nil
	m.every = nil
	m.open = nil
	m.child = map[Key][]Key{}
	m.parent = map[Key]Key{}
	m.dep = map[Key]int{}
	var none Key
	m.walk(m.ordered(m.roots, order), 0, none, order, true)
	return m.lines
}

// ordered 按当前排序把同层兄弟排一遍。克隆一份再排：宿主给的切片不能被件改动，
// 而 child 记的必须是排好的那份，否则「跳到第一个孩子」与屏幕上的顺序会对不上。
func (m *treeGridModel[Item, Key]) ordered(list []Item, order ui.SortOrder) []Item {
	if order.Column == "" || m.o.Compare == nil || len(list) < 2 {
		return list
	}
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b Item) int {
		r := m.o.Compare(order.Column, a, b)
		if order.Descending {
			return -r
		}
		return r
	})
	return out
}

// walk 深度优先摊一层，顺手把父行与层深记进表：引导线与键盘都按它们问话，
// 每次都扫一遍行区的话动画就跑不动了。emit 为假是「上面有人折叠着」：
// 这一层不出行，但 child 与 every 照样记账，否则折叠着的枝被勾选时算不清半勾。
// 排序只动同层兄弟：树的层级是数据本身，把它跟着列排走就不是树了。
func (m *treeGridModel[Item, Key]) walk(list []Item, depth int, up Key, order ui.SortOrder, emit bool) {
	for _, it := range list {
		k := m.key(it)
		m.dep[k] = depth
		if depth > 0 {
			m.parent[k] = up
		}
		if emit {
			// kind 必须写明是行：它的零值是 treeGridNone，不写的话画到这一行时
			// 会被当成「取失败」那一条，整张表都换成重试行。
			m.lines = append(m.lines, treeGridLine[Item, Key]{item: it, key: k, depth: depth, kind: treeGridRow})
			m.all = append(m.all, k)
		}
		m.every = append(m.every, k)
		kids, known := m.kidsOf(it)
		kids = m.ordered(kids, order)
		if len(kids) > 0 {
			ids := make([]Key, len(kids))
			for i, kid := range kids {
				ids[i] = m.key(kid)
			}
			m.child[k] = ids
			if emit {
				m.open = append(m.open, k)
			}
			m.walk(kids, depth+1, k, order, emit && m.o.Expanded.Has(k))
			continue
		}
		if !m.expandable(it, k, known) {
			continue
		}
		// 折叠着的也进 open：「展开全部」得把深处的枝一起摊开，不然只开一层。
		m.open = append(m.open, k)
		if !emit || !m.o.Expanded.Has(k) {
			continue
		}
		switch m.state[k] {
		case treeGridFetched:
			// 走到这里说明 kids 为空是「确认真的没有」：children 交回过空切片。
			continue
		case treeGridFailed:
			m.lines = append(m.lines, treeGridLine[Item, Key]{item: it, key: k, depth: depth + 1, kind: treeGridFault})
		default:
			if m.o.Load == nil {
				// 没有取处的表只能等宿主补孩子：Folded 已经报出去，下一轮 items 里
				// 该带着这一枝。这里挂一条「正在取」只会永远转下去。
				continue
			}
			m.request(k)
			m.lines = append(m.lines, treeGridLine[Item, Key]{item: it, key: k, depth: depth + 1, kind: treeGridBusy})
		}
	}
}

// kidsOf 取一个 item 本帧带着的孩子，并说这份答案是不是宿主直接给了的：
// children 交回 nil 是说「我没带，去问 Load」，交回空切片才是「确认它是叶子」。
// 取回来的那份单独存着，known 也认它：取过又答「没有」的，与带着空切片的一律是叶。
func (m *treeGridModel[Item, Key]) kidsOf(it Item) ([]Item, bool) {
	if kids := m.children(it); kids != nil {
		return kids, true
	}
	if kids, ok := m.kids[m.key(it)]; ok {
		return kids, true
	}
	return nil, false
}

// expandable 报告这一行值不值得给箭头：本帧带着孩子、宿主说有（HasKids），
// 或者压根没人答过而件可以自己去取——后几种都要让人能再看一眼结果。
// 空切片与 nil 在这里是两件事：children 答过「没有」就是叶子，不该再挂一支
// 箭头让人去点一趟取子，取回来的那一趟答「没有」也一样。
func (m *treeGridModel[Item, Key]) expandable(it Item, k Key, known bool) bool {
	if m.o.HasKids != nil && m.o.HasKids(it) {
		return true
	}
	if known {
		return false
	}
	return m.o.Load != nil
}

// fold 把一枝摊开或合上，返回是否真的动了。合上时取消在途的那一次取子，
// 免得白跑一趟网络；已经取回来的孩子留着，再展开不必重取。
func (m *treeGridModel[Item, Key]) fold(k Key, want bool) bool {
	if m.o.Expanded.PeekHas(k) == want {
		return false
	}
	if want {
		m.o.Expanded.Add(k)
		m.request(k)
	} else {
		m.o.Expanded.Delete(k)
		m.unqueue(k)
		if cf := m.cancel[k]; cf != nil {
			cf()
			delete(m.cancel, k)
			delete(m.req, k)
			if m.state[k] == treeGridFetching {
				m.state[k] = treeGridToFetch
			}
		}
	}
	if m.o.Folded != nil {
		m.o.Folded(k, want)
	}
	return true
}

// everyOpen 报告每一枝可展开的是不是都摊开了，表头那颗按钮按它换图标。
func (m *treeGridModel[Item, Key]) everyOpen() bool {
	if len(m.open) == 0 {
		return false
	}
	for _, k := range m.open {
		if !m.o.Expanded.Has(k) {
			return false
		}
	}
	return true
}

// toggleOpenAll 一次摊开或合上全表，返回摊开后的样子。合上时逐枝走 fold，
// 为的是把取消与 Folded 汇报都走全，别从旁边绕过自己那套规矩。
func (m *treeGridModel[Item, Key]) toggleOpenAll() bool {
	want := !m.everyOpen()
	for _, k := range m.open {
		m.fold(k, want)
	}
	return want
}

// subtree 沿 child 往下收一圈，包含 k 自己。勾选一整枝与 shift+箭头
// 整枝折叠问的都是同一件事，所以只留这一份。
func (m *treeGridModel[Item, Key]) subtree(k Key) []Key {
	var out []Key
	stack := []Key{k}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, cur)
		stack = append(stack, m.child[cur]...)
	}
	return out
}

// pick 勾或撤一整枝，再把祖先的位补算一遍。只认已经摊平出来的孩子：
// 折叠着的分支下面有什么，件并不知道，替宿主猜一份反而把数据勾坏了。
func (m *treeGridModel[Item, Key]) pick(k Key, on bool) {
	if m.o.Selected == nil {
		return
	}
	for _, x := range m.subtree(k) {
		m.o.Selected.Set(x, on)
	}
	m.normalize()
}

// normalize 自底向上补祖先的勾选：孩子全勾了父行才算勾，有一个没勾就退回不勾，
// 半勾的样子由 mixed 现算，不落进集合里。every 是前序，倒着走孩子就在父亲前面。
func (m *treeGridModel[Item, Key]) normalize() {
	if m.o.Selected == nil {
		return
	}
	for i := len(m.every) - 1; i >= 0; i-- {
		k := m.every[i]
		kids := m.child[k]
		if len(kids) == 0 {
			continue
		}
		every := true
		for _, kid := range kids {
			if !m.o.Selected.PeekHas(kid) {
				every = false
				break
			}
		}
		m.o.Selected.Set(k, every)
	}
}

// mixed 报告这一枝是不是「勾了一半」：父行自己没勾，但下面有人勾着。
// 三条读数都得走响应式那一套：本行自己那一格用 Has 而不是 Peek，因为它进集合
// 又退出来时，这一格得认得该重算——少了这一读，绑定就在一趟短路里把依赖全丢光，
// 此后孩子怎么勾它都不会再醒，屏幕上只剩一个永远显不出减号的框。
func (m *treeGridModel[Item, Key]) mixed(k Key) bool {
	if m.o.Selected == nil || m.o.Selected.Has(k) {
		return false
	}
	for _, kid := range m.child[k] {
		if m.o.Selected.Has(kid) || m.mixed(kid) {
			return true
		}
	}
	return false
}

// allState 是表头那颗全选框的样子：全根在集合里才算勾，
// 集合非空又没全就在中间态。用 Peek 读，因为这里只答一帧的问题，
// 而表头那一颗另有 memo 去订阅。
func (m *treeGridModel[Item, Key]) allState() (on, mixed bool) {
	if m.o.Selected == nil || len(m.roots) == 0 {
		return false, false
	}
	every := true
	for _, root := range m.roots {
		if !m.o.Selected.PeekHas(m.key(root)) {
			every = false
			break
		}
	}
	if every {
		return true, false
	}
	return false, m.o.Selected.PeekLen() > 0
}

// toggleAll 一次勾满或撤掉整张表。用 every 而不是摊出来的那几行：折叠着的枝
// 下面还有什么，本帧的账里记着，只勾得着「屏幕上那几行」的话，父亲会被
// normalize 退回去，全选那一按看着就像只勾了一半。
func (m *treeGridModel[Item, Key]) toggleAll() {
	if m.o.Selected == nil {
		return
	}
	if on, _ := m.allState(); on {
		m.o.Selected.Clear()
		return
	}
	m.o.Selected.Replace(m.every...)
	m.normalize()
}

// anchor 报告一行的直接父行：引导线只把「光标所在那一枝与其孩子」画亮，
// 其余照旧淡着，不然整屏竖线会把字压糊。表里查不到就是根行。
func (m *treeGridModel[Item, Key]) anchor(k Key) (Key, bool) {
	p, ok := m.parent[k]
	return p, ok
}

// branch 报告一行值不值得接左/右键：已知有孩子，或者在可展开那份账上。
func (m *treeGridModel[Item, Key]) branch(k Key) bool {
	return len(m.child[k]) > 0 || slices.Contains(m.open, k)
}

// chosen 按屏幕顺序收当前勾着的行，供复制。折叠着下面没摊出来的不算：
// 件看不见它们，抄一份宿主没看见的内容反而像弄错了范围。
func (m *treeGridModel[Item, Key]) chosen() []Item {
	if m.o.Selected == nil {
		return nil
	}
	var out []Item
	for _, l := range m.lines {
		if l.kind != treeGridRow || !m.o.Selected.PeekHas(l.key) {
			continue
		}
		out = append(out, l.item)
	}
	return out
}

// shown 按屏幕顺序收当前勾着的 key，页脚那句汇总靠它说话。与 chosen 同一范围，
// 但走响应式那一份 Has：页脚那一格是绑定，得在孩子被勾上时自己重算。
func (m *treeGridModel[Item, Key]) shown() []Key {
	if m.o.Selected == nil {
		return nil
	}
	var out []Key
	for _, l := range m.lines {
		if l.kind == treeGridRow && m.o.Selected.Has(l.key) {
			out = append(out, l.key)
		}
	}
	return out
}

// cell 把本行这一帧的状态交给宿主画的那一格。四个读数都从代次上读，所以懒加载
// 落回、折叠与取失败都能把留着的那一格叫醒（ui.Show(cell.Loading, …) 那一类）。
func (m *treeGridModel[Item, Key]) cell(k Key) TreeGridCell {
	return TreeGridCell{
		Expanded:    func() bool { return m.o.Expanded.Has(k) },
		HasChildren: func() bool { _ = m.ver.Get(); return m.branch(k) },
		Loading:     func() bool { _ = m.ver.Get(); return m.state[k] == treeGridFetching },
		LoadError:   func() bool { _ = m.ver.Get(); return m.state[k] == treeGridFailed },
	}
}

// last 报告这一行是不是行区最后一条：末行的底线在贴着内容的表里会叠上外框。
func (m *treeGridModel[Item, Key]) last(l treeGridLine[Item, Key]) bool {
	n := len(m.lines)
	return n > 0 && m.lines[n-1].key == l.key && m.lines[n-1].kind == l.kind
}

// below 报告紧跟这一行的那一层有多深，没有下一行则 -1。引导线只问一件事：
// 这根竖线下面还有没有同一枝的内容，没有就得在本行收口。画线只发生在视口里
// 那十几行上，扫一遍行区比给每行再记一张表便宜。
func (m *treeGridModel[Item, Key]) below(l treeGridLine[Item, Key]) int {
	for i, x := range m.lines {
		if x.key != l.key || x.kind != l.kind {
			continue
		}
		if i+1 < len(m.lines) {
			return m.lines[i+1].depth
		}
		return -1
	}
	return -1
}
