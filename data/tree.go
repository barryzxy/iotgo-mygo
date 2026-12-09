package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one row of a Tree: a folder, or a leaf standing inside one.
// Folders and leaves share the shape because a browser shows them in one
// column, and a chooser that lists only folders is the same column with the
// leaves left out (that is what DirTree does).
type Item struct {
	// Key names the row to the host. Open and chosen hold keys, so it has
	// to be unique across the whole tree, not just among the siblings.
	// An id is the usual choice; a path works too.
	Key string
	// Name is the row text. Unlike Key it may hold anything, slashes and
	// twins included, so a filter can leave two rows reading the same.
	Name string
	// Folder marks a row that can open. A leaf spares the arrow's slot so
	// both rows start their text on the same line.
	Folder bool
	// Kids says the folder holds rows the host left out of this frame. A
	// tree listing a shut folder without its children keeps its arrow only
	// through this, and the arrow is where a fold gets opened.
	Kids bool
	// Count is the small number after the name: items held, entries found.
	Count int
	// ShowCount prints it. Folders usually do; leaves say nothing.
	ShowCount bool
	// Icon is a kebab name. Empty picks folder, or file, by kind.
	Icon string
	// Trailing draws what the host wants after the name: a badge, a time, a
	// hit. It runs inside the row's pass, so it may read Clicked for its own
	// taps and needs the frame's context to draw anything at all.
	Trailing func()
	// Children are the rows one level down, in whatever order the host
	// wants them. Filtering and sorting stay the host's business.
	Children []Item
}

// TreeOptions tune a Tree.
type TreeOptions struct {
	// Expand names the arrow; it takes the name.
	Expand string
	// Tap hands a folder row's click to the host. A browser wants that
	// click to open the folder and note where the next item lands, which
	// is more than choosing it; a chooser wants the choice alone and leaves
	// this nil, and the tree then opens and shuts the folder itself.
	Tap func(key string)
	// Picked hands the host a leaf row's choice, by click or by key: the
	// tree marks the row chosen and nothing more — what reading that note
	// means is the host's business. A view assembled once cannot watch the
	// chosen pointer it passed in, so a host that opens files from a tree
	// needs this hook and not a frame boundary. Folder rows are Tap's.
	Picked func(key string)
	// Folded reports an arrow's turn: the set already changed, and the
	// host that lists a shut folder without what is inside it owes a
	// re-flatten to show the rows the fold reveals. A host whose items
	// carry every child needs nothing here — the tree walks them itself.
	Folded func(key string, open bool)
	// Drag names the value a row carries when the pointer drags it out;
	// nil leaves that row where it stands. The host chooses what that
	// value is, and gets it back at Drop. It goes on the list's own row,
	// so a draggable row still answers a click like any other.
	Drag func(key string) any
	// Takes says whether a row accepts a value: it gates both the row's
	// highlight and the drop itself, so a row that refuses never answers.
	// nil takes whatever Drag handed out.
	Takes func(key string, v any) bool
	// Drop hands the host a value let go over one of its rows. The row
	// already said it takes that value, so the host need not re-check.
	Drop func(key string, v any)
	// Menu returns the context menu of one row, which the secondary click
	// opens where the row stands; the menu key does the same for the row
	// chosen while the tree has the focus. Nil for a row with nothing to
	// offer, so an empty menu never pops. The build runs as the menu opens
	// and again in the frame after an item was chosen, where Chosen reports
	// it. A rename or delete belongs next to the row it names, not in
	// a bar above the whole tree.
	Menu func(key string) func(m *ui.Menu)
	// RowPadding is the row's inset. A tree is denser than a list, so the
	// default is theme.InsetBar and not InsetRow.
	RowPadding theme.Inset
	// RowHeight pins a row; zero lets the content decide.
	RowHeight float32
	// Height of the whole tree; zero gives the default.
	Height float32
	// KeepAccent paints the chosen row in the accent whatever holds the
	// keyboard — what a tree beside an editor needs, since the editor
	// keeps the keys and the row would otherwise fall back to grey.
	KeepAccent bool
	// Empty draws the column when there is no row at all. Saying why is the
	// host's business: nothing found and nothing ever written are two
	// different news.
	Empty func()
}

// treeRow is a flattened row and how deep it stands.
type treeRow struct {
	item  Item
	depth int
}

// foldable reports a row that can be opened: the tree carries what is
// inside it, or the host says there is more than it brought this frame.
func (it Item) foldable() bool { return it.Kids || len(it.Children) > 0 }

// Tree is a folder tree that scrolls: rows flatten depth-first, a folder's
// children show only while it is open, and one row at a time is chosen.
// open holds the keys the host folded out; chosen is the key it stands on.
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
	// The rows follow the folds: an open set is reactive, so ui.Dynamic lays
	// the column out again when a folder is folded or opened, where 1.0 builds
	// a view once and rows walked at build time would leave every folder shut.
	// The choice is peeked at and never read, because a click that built the
	// column again would make a new list and take the keyboard focus with the
	// old one: the rows after it would answer the pointer alone.
	sel := host(chosen)
	// idx is the cursor of the column the last build laid out. The
	// folds move the rows and build a new list, so the cursor is made
	// with it, stood on the row the choice shows at; the choice is
	// peeked and never read, since a click that built the column again
	// would take the keyboard focus with the old list.
	var idx *ui.Signal[int]
	// rowAt is the cursor's place in this build's column: the choice, or
	// none when it fell out of the rows — the note got deleted, the
	// folder shut, the filter moved on. Zero would sit the cursor on the
	// first row instead, so the first click there would change nothing
	// and the row answer nobody.
	rowAt := func(rows []treeRow, key string) int {
		for i, r := range rows {
			if r.item.Key == key {
				return i
			}
		}
		return -1
	}
	// rows is the column of this build, kept for the watch below: a choice the
	// host makes itself has to move the cursor over the rows that are showing.
	var rows []treeRow
	root.Children(func() {
		ui.Dynamic(func() {
			rows = rows[:0]
			seen := map[string]bool{}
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
					rows = append(rows, treeRow{it, depth})
					if it.Folder && open.Has(it.Key) {
						walk(it.Children, depth+1)
					}
				}
			}
			walk(items, 0)
			if len(rows) == 0 {
				// No list when there is nothing to list: it grows into the box
				// and pushes the empty state's sentence to the bottom of it.
				o.Empty()
				return
			}
			idx = ui.NewSignal(rowAt(rows, sel.Peek()))
			// A row is a target: the kernel gives a dragged value to the
			// innermost element that asked for its type, so both DragOver and
			// Drop are read every frame, hover or no hover. The source is not
			// here: it goes on the list's own row through DragRows, because a
			// draggable element inside a row takes the press and the row then
			// stops choosing what it is clicked on.
			decorate := func(it Item) func(ui.Element) {
				if o.Drop == nil {
					return nil
				}
				return func(row ui.Element) {
					wants := func(v any) bool { return o.Takes == nil || o.Takes(it.Key, v) }
					// 1.0 hands a drag over and a drop to the row's own handlers
					// rather than letting the row read them each frame. A row
					// that refuses what is carried never lights up, and the drag
					// ends as the miss it was instead of landing on it.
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
			// Dragged rows come by index into the flattened list, which is this
			// frame's; the guard is for the input handled after a rebuild moved
			// rows out from under it.
			var dragRows func([]int) any
			if o.Drag != nil {
				dragRows = func(rs []int) any {
					if len(rs) == 0 || rs[0] < 0 || rs[0] >= len(rows) {
						return nil
					}
					return o.Drag(rows[rs[0]].item.Key)
				}
			}
			list := VirtualList(label, len(rows), idx, func(i int, r ui.ListRow) {
				it := rows[i].item
				// 无障碍：行本身要说得出自己是树里的一项，名字就是 item.Name；
				// 否则屏幕阅读器只能听见一串 list item 却没有层级，测试也没办法
				// 用 ui.RoleTreeItem + 名字定位到具体那一行。
				r.Element().Role(ui.RoleTreeItem).Label(it.Name)
				glyph := it.Icon
				if glyph == "" {
					if it.Folder {
						glyph = "folder"
					} else {
						glyph = "file"
					}
				}
				// The menu goes on the list's own row and not on what the row
				// holds: the menu key opens the menu of the row the list chose,
				// and asks that row for it, so a menu set on the text inside
				// answers the pointer alone and leaves the key mute.
				if o.Menu != nil {
					if build := o.Menu(it.Key); build != nil {
						r.Element().ContextMenu(build)
					}
				}
				// What the row means runs on the click, not on the press that
				// chose it: a press may still drag the row out, and an action
				// taken as it goes down would rebuild the column under the
				// drag it just began (a folder folded on its own press takes
				// the drag source's node away with the rows). 1.0 reports a
				// choice as the press lands, so the cursor still moves then;
				// the action lands as the pointer is let go, as Clicked did
				// before 1.0, and a drag never answers as a click.
				r.Element().OnClick(func() {
					sel.Set(it.Key)
					// The arrow folds a branch; a row's click answers another
					// question. A browser opens the folder it lands on, and only
					// a host that knows what a folder means to it can say so —
					// hence Tap.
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
				// Kids counts as well: a shut folder whose children the host did
				// not carry this frame still has to say it can be opened. A row
				// borrows its indent and arrow from the helper every tree here
				// uses; everything after the arrow belongs to the row itself.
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
				// The list reports the row the user chose; the key is what the
				// host keeps, so a column rebuilt for another filter stands the
				// cursor on the same row again. Choosing is all it does: the
				// row's own click (above) carries what the key means.
				Picked: func(i int) {
					if !valid(i, len(rows)) {
						return
					}
					it := rows[i].item
					sel.Set(it.Key)
					kit.Log("Tree", "chose", "key", it.Key, "depth", rows[i].depth)
				},
			})
			list.Style(s.Grow(1), s.MinHeight(0))
		})
		// A choice the host made itself moves the cursor too, without building
		// the column again: the rows are this build's, and the key they hold
		// is what the host keeps.
		ui.Watch(sel.Get, func(v, was string) {
			if v == was || idx == nil {
				return
			}
			idx.Set(rowAt(rows, v))
		})
	})
	return root
}
