package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item 是 Tree 的一行：文件夹，或其中的叶子。
// 文件夹与叶子共用形状，浏览器在同一列展示；
// 只列文件夹的选择器也是此列，去掉叶子即可（DirTree 如此）。
type Item struct {
	// Key 向宿主命名此行；Open 与 chosen 存 key，须
	// 整棵树唯一，不限于兄弟之间。
	// 常用 id；path 也可以。
	Key string
	// Name 是行文案；Unlike Key 可含斜杠与重名，
	// 过滤器可让两行显示相同文字。
	Name string
	// Folder 标记可展开的行；叶子不占箭头位，
	// 两种行文案从同一列起笔。
	Folder bool
	// Kids 表示文件夹还有宿主本帧未带的子行。
	// 列出不带子节点的关闭文件夹时，靠它仍显示箭头；
	// 箭头即折叠展开处。
	Kids bool
	// Count 是名称后的小数字：条目数或命中数。
	Count int
	// ShowCount 控制是否显示；文件夹常用，叶子通常关。
	ShowCount bool
	// Icon 为 kebab 图标名；空则按 folder/file 默认。
	Icon string
	// Trailing 在名称后绘制宿主附加内容：徽标、时间等。
	// 在行绘制 pass 内执行，可读 Clicked 处理点击；
	// 需要 frame 的 context 才能画。
	Trailing func()
	// Children 是下一层行，顺序由宿主决定；
	// 过滤与排序归宿主处理。
	Children []Item
}

// TreeOptions 用于配置 Tree。
type TreeOptions struct {
	// Expand 命名箭头；参数为名称。
	Expand string
	// Tap 把文件夹行点击交给宿主；浏览器要打开并记下落点，
	// 不止于选中；选择器只要选中，留 nil，
	// 树自行开合文件夹。
	Tap func(key string)
	// Picked 把叶子行的选中交给宿主，点击或按键皆可；
	// 树只标记选中，含义归宿主。视图只装配一次，
	// 无法监视传入的 chosen 指针；从树打开文件需此钩子，
	// 非 frame 边界。文件夹行走 Tap。
	Picked func(key string)
	// Submitted 报告回车或双击的叶子行，交其 key：
	// 选中把光标放好，提交才是「就这一份」。文件夹行不当提交
	// （它没有内容可载入），两击的展开收起仍归箭头与 Tap。
	// 与 Table、GridTable 的 Submitted 同义。
	Submitted func(key string)
	// Folded 报告箭头与左右键的开合：集合已变；宿主若列出
	// 无内装的关闭文件夹，须重新扁平化以显示展开行。
	// 数据自带全部子节点时可不设——树自行遍历。
	Folded func(key string, open bool)
	// Drag 定义行被拖出时携带的值；nil 表示不可拖。
	// 宿主决定值，并在 Drop 收回。挂在列表行上，
	// 可拖行仍可正常响应点击。
	Drag func(key string) any
	// Takes 判断行是否接受拖入值；同时门控高亮与 Drop。
	// 拒绝则永不响应；nil 接受 Drag 给出的任何值。
	Takes func(key string, v any) bool
	// Drop 把释放在某行上的值交给宿主；
	// 行已接受该值，宿主无需再判。
	Drop func(key string, v any)
	// Menu 返回行的上下文菜单；副击在行处打开，
	// 菜单键对焦点行同样有效。无项则 nil，
	// 避免空菜单。打开时构建，选中项后
	// 再构建一帧，Chosen 报告结果。重命名/删除
	// 应挨住行，而非整树上的工具条。
	Menu func(key string) func(m *ui.Menu)
	// RowPadding 为行内边距；树比列表密，
	// 默认 theme.InsetBar 而非 InsetRow。
	RowPadding theme.Inset
	// RowHeight 固定行高；零则由内容决定。
	RowHeight float32
	// Height 为整棵树高度；零则用默认。
	Height float32
	// KeepAccent 让选中行保持 accent，无论键盘在谁。
	// 旁侧编辑器占键盘时仍要高亮选中行，
	// 否则选中行会退回灰色。
	KeepAccent bool
	// Empty 在无行时绘制列；原因文案归宿主：
	// 「未找到」与「从未写入」是两类信息。
	Empty func()
}

// treeRow 是扁平化的一行及其深度。
// chain 是本行往上的祖先 key，长度即深度：引导线要按层问「这根线是不是光标
// 那一枝的」，摊平时顺手记下，比画线时再往回爬一趟便宜。
type treeRow struct {
	item  Item
	depth int
	chain []string
}

// depthBelow 报紧跟这一行的那一层有多深，没有下一行则 -1。引导线只问一件事：
// 这根竖线下面还有没有同一枝的内容，没有就得在本行中线收口。行区就是摊平的
// 这一列，所以本行之后那一行说了就算，不必给每行再记一张表。
func depthBelow(rows []treeRow, i int) int {
	if i+1 >= len(rows) {
		return -1
	}
	return rows[i+1].depth
}

// foldable 报告行可否展开：树已带子节点，
// 或宿主声明本帧外还有内容。
func (it Item) foldable() bool { return it.Kids || len(it.Children) > 0 }

// Tree 是可滚动的文件夹树：深度优先扁平化，
// 仅展开文件夹显示子行，一次选中一行。
// open 存已展开的 key；chosen 为当前选中 key。
func Tree(label string, items []Item, open *ui.Set[string], chosen *string, o TreeOptions) ui.Element {
	c := ui.Current()
	if label == "" || open == nil || chosen == nil {
		panic(fmt.Sprintf("data: Tree %q needs rows, open keys and a choice", label))
	}
	if len(items) == 0 && o.Empty == nil {
		panic(fmt.Sprintf("data: Tree %q has no rows and no empty state", label))
	}
	def(&o.Expand, "Expand %s")
	if o.RowPadding == 0 {
		o.RowPadding = theme.InsetBar
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleTree).Label(label)
	// 行随折叠变化：open 集合可响应，ui.Dynamic 在
	// 开合时重排；1.0 只构建一次视图，构建时遍历会令文件夹全关。
	// chosen 只 Peek 不 Read，否则重建列表会带走键盘焦点，
	// 后续行只能响应指针。
	sel := host(chosen)
	// idx 是上次构建列的光标。折叠移动行并新建列表，
	// 光标随之落在选中行；chosen 仍只 Peek，
	// 避免重建时焦点被旧列表带走。
	var idx *ui.Signal[int]
	// rowAt 是本构建列中光标下标：选中 key 对应行，
	// 或 -1（key 已删、文件夹关、过滤变更）。
	// 不可用 0 代替 -1，否则首行点击无效。
	rowAt := func(rows []treeRow, key string) int {
		for i, r := range rows {
			if r.item.Key == key {
				return i
			}
		}
		return -1
	}
	// rows 是本构建的列，供下方 Watch：宿主改选中时
	// 须在当前行上移动光标。
	var rows []treeRow
	// chainOf 按 key 记下每一行往上的祖先，引导线拿光标那一行的链与本行的链
	// 逐层比一下，才知道哪根线该跟着提亮。与 rows 同一条命，重建一次换一张。
	var chainOf map[string][]string
	root.Children(func() {
		ui.Dynamic(func() {
			rows = rows[:0]
			chainOf = map[string][]string{}
			seen := map[string]bool{}
			// path 是当前这一枝的祖先 key：只在本层往下走时推一个名字，
			// 回来时弹掉，所以它的长度恰好就是下一层的深度。
			var path []string
			var walk func(is []Item, depth int)
			walk = func(is []Item, depth int) {
				for _, it := range is {
					if it.Key == "" || seen[it.Key] {
						panic(fmt.Sprintf("data: Tree %q keys need text and no twins", label))
					}
					if it.Count < 0 {
						panic(fmt.Sprintf("data: Tree %q counts must not be negative", label))
					}
					seen[it.Key] = true
					rows = append(rows, treeRow{it, depth, slices.Clone(path)})
					chainOf[it.Key] = rows[len(rows)-1].chain
					if it.Folder && open.Has(it.Key) {
						path = append(path, it.Key)
						walk(it.Children, depth+1)
						path = path[:len(path)-1]
					}
				}
			}
			walk(items, 0)
			if len(rows) == 0 {
				// 无可列行时不建列表；空状态占满盒子，
				// 文案贴底显示。
				o.Empty()
				return
			}
			idx = ui.NewSignal(rowAt(rows, sel.Peek()))
			// 键盘折叠：原生 ui.Tree 的左右按在目录行上开合，本件建在
			// VirtualList 上，列表只认上下、不知道层级，所以这一半得树自己接。
			// 只接「还没成」的那一下：Right 摊开关着的、Left 折上开着的，
			// 已是要的样子就让键回列表（回父行、进子行是光标的事，不是折叠的事）。
			foldKeys := func(k ui.KeyEvent) bool {
				if k.Mods != 0 || k.Key != ui.KeyLeft && k.Key != ui.KeyRight {
					return false
				}
				i := idx.Peek()
				if i < 0 || i >= len(rows) {
					return false
				}
				it := rows[i].item
				if !it.Folder || !it.foldable() {
					return false
				}
				want := k.Key == ui.KeyRight
				if open.PeekHas(it.Key) == want {
					return false
				}
				toggle(open, it.Key)
				if o.Folded != nil {
					o.Folded(it.Key, want)
				}
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Tree", "folded", "key", it.Key, "open", want)
				return true
			}
			// 行是拖放目标：内核把拖值给最内层索要类型的元素，
			// DragOver 与 Drop 每帧都读。拖源不在此：
			// 经 DragRows 挂在列表行上，行内可拖元素会抢走 press，
			// 行便不再把点击当选中。
			decorate := func(it Item) func(ui.Element) {
				if o.Drop == nil {
					return nil
				}
				return func(row ui.Element) {
					wants := func(v any) bool { return o.Takes == nil || o.Takes(it.Key, v) }
					// 1.0 把 drag over 与 drop 交给行自己的 handler，
					// 而非每帧由行读取。拒收的行不高亮，
					// 拖放以 miss 结束而非误落。
					hot := ui.NewSignal(false)
					row.OnDragOver(func(v any, over bool) { hot.Set(over && wants(v)) })
					row.Style(s.When(func() bool { return hot.Get() }, s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Radius(t.Radius)))
					row.OnDrop(func(v any, _ ui.Point) {
						if !wants(v) {
							return
						}
						o.Drop(it.Key, v)
						root.SetChanged()
						sound.Play(sound.Drop)
					})
				}
			}
			// 拖行按本帧扁平列表下标定位；
			// 重建后行已移走，须防越界输入。
			var dragRows func([]int) any
			if o.Drag != nil {
				dragRows = func(rs []int) any {
					if len(rs) == 0 || rs[0] < 0 || rs[0] >= len(rows) {
						return nil
					}
					return o.Drag(rows[rs[0]].item.Key)
				}
			}
			// geom 是引导线要的四个数，与 branch 画的缩进、箭头一格同一套口径：
			// 行自己的左内衬是 Space(1)，每深一层垫 Space(4)，箭头那一格宽 Space(6)，
			// 竖线量到箭头中心。中线就是行高折半：定了行高就在行高上折，没定就用
			// 箭头那一格的高度折半——行内容最高的就是它。
			geom := treeGeom{indent: t.Space(4), slot: t.Space(6), left: o.RowPadding.Pad() + t.Space(1)}
			if o.RowHeight > 0 {
				geom.mid = o.RowPadding.Pad() + o.RowHeight/2
			} else {
				geom.mid = o.RowPadding.Pad() + t.Space(3)
			}
			list := VirtualList(label, len(rows), idx, func(i int, r ui.ListRow) {
				it := rows[i].item
				// 无障碍：行本身要说得出自己是树里的一项，名字就是 item.Name，
				// 在第几层；否则屏幕阅读器只能听见一串 list item 却没有层级，
				// 测试也没办法用 ui.RoleTreeItem + 名字定位到具体那一行。
				r.Element().Role(ui.RoleTreeItem).Level(rows[i].depth + 1).Label(it.Name)
				// 引导线铺在行上、branch 之前：绝对定位的子件不占排布位，而 ZIndex(-1) 把线
				// 压到后画的箭头与字下面，所以先后不再要紧；它量的是整个列表行，才能一行接
				// 一行连起来——行自己的内衬不算在内，中线也得把列表行的上下内衬折进去。
				if len(rows[i].chain) > 0 {
					treeGuides(geom, rows[i].chain, func(d int) bool { return depthBelow(rows, i) > d },
						sel.Get, func(k string) []string { return chainOf[k] })
				}
				glyph := it.Icon
				if glyph == "" {
					if it.Folder {
						glyph = "folder"
					} else {
						glyph = "file"
					}
				}
				// 菜单挂在列表行上，而非行内子元素：
				// 菜单键向列表选中行索取菜单；设在内部文本上
				// 只能响应指针，菜单键无效。
				if o.Menu != nil {
					if build := o.Menu(it.Key); build != nil {
						r.Element().ContextMenu(build)
					}
				}
				// 行语义在 Click 执行，而非选中它的 press；
				// press 可能开始拖行，按下即动作会重建列。
				// 1.0 在 press 落地时报告选中，光标会动；
				// 动作在松手时触发，如旧版 Clicked；拖不算点击。
				r.Element().OnClick(func() {
					sel.Set(it.Key)
					// 箭头折叠分支；行点击回答另一问题。
					// 浏览器打开落点文件夹；语义归宿主——故用 Tap。
					if it.Folder {
						if o.Tap != nil {
							o.Tap(it.Key)
						} else if it.foldable() {
							toggle(open, it.Key)
							if o.Folded != nil {
								o.Folded(it.Key, open.PeekHas(it.Key))
							}
							root.SetChanged()
						}
					} else if o.Picked != nil {
						o.Picked(it.Key)
					}
					kit.Log("Tree", "clicked", "key", it.Key)
				})
				// Kids 同理：宿主未带子节点的关闭文件夹仍须显示可展开。
				// 行向 branch 借用缩进与箭头；箭头之后归行自定。
				branch(root, "Tree", fmt.Sprintf(o.Expand, it.Name), it.Key, rows[i].depth,
					it.foldable(), open, decorate(it), func(key string, isOpen bool) {
						if o.Folded != nil {
							o.Folded(key, isOpen)
						}
					}, func() {
						text := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center))
						if o.RowHeight > 0 {
							text.Style(s.Height(o.RowHeight))
						}
						text.Children(func() {
							ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent), s.NoShrink(true))
							ui.Text(it.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if it.ShowCount {
								kit.Numeric(fmt.Sprint(it.Count)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							}
							if it.Trailing != nil {
								it.Trailing()
							}
						})
					})
			}, VirtualListOptions{
				Height:     o.Height,
				RowPadding: o.RowPadding,
				KeepAccent: o.KeepAccent,
				DragRows:   dragRows,
				Keys:       foldKeys,
				// 列表报告用户选中行；宿主存 key，
				// 过滤重建后光标仍对齐同一 key。
				// 列表只做选中；key 含义由行点击（上）承担。
				Picked: func(i int) {
					if !valid(i, len(rows)) {
						return
					}
					it := rows[i].item
					sel.Set(it.Key)
					kit.Log("Tree", "chose", "key", it.Key, "depth", rows[i].depth)
				},
				// 提交只在叶子上说话：文件夹双击该发生的是开合，
				// 不是载入一份不存在的内容。下标按本构建的行取，
				// 重建后已移走的行须挡住。
				Submitted: func(i int) {
					if o.Submitted == nil || !valid(i, len(rows)) {
						return
					}
					if it := rows[i].item; !it.Folder {
						kit.Log("Tree", "submitted", "key", it.Key)
						o.Submitted(it.Key)
					}
				},
			})
			list.Style(s.Grow(1), s.MinHeight(0))
		})
		// 宿主自改选中也移动光标，无需重建列：
		// 行属本构建，key 与宿主一致。
		ui.Watch(sel.Get, func(v, was string) {
			if v == was || idx == nil {
				return
			}
			idx.Set(rowAt(rows, v))
		})
	})
	return root
}
