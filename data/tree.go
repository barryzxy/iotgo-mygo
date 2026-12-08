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
	Trailing func(c *ui.Context)
	// Children are the rows one level down, in whatever order the host
	// wants them. Filtering and sorting stay the host's business.
	Children []Item
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// TreeOptions tune a Tree.
type TreeOptions struct {
	// Expand names the arrow; it takes the name.
	Expand string
	// Tap hands a folder row's click to the host. A browser wants that
	// click to open the folder and note where the next item lands, which
	// is more than choosing it; a chooser wants the choice alone and leaves
	// this nil, and the tree then opens and shuts the folder itself.
	Tap func(key string)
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
	// State keeps the scroll, the row identity and the cursor in the host,
	// so a tree rebuilt for another filter still stands on the same row.
	State *ui.ListState
	// KeepAccent paints the chosen row in the accent whatever holds the
	// keyboard — what a tree beside an editor needs, since the editor
	// keeps the keys and the row would otherwise fall back to grey.
	KeepAccent bool
	// Empty draws the column when there is no row at all. Saying why is the
	// host's business: nothing found and nothing ever written are two
	// different news.
	Empty func(c *ui.Context)
}

// treeRow is a flattened row and how deep it stands.
type treeRow struct {
	item  Item
	depth int
}

// foldable reports a row that can be opened: the tree carries what is
// inside it, or the host says there is more than it brought this frame.
func (it Item) foldable() bool { return it.Kids || len(it.Children) > 0 }

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// Tree is a folder tree that scrolls: rows flatten depth-first, a folder's
// children show only while it is open, and one row at a time is chosen.
func Tree(label string, items []Item, open *ui.Selection[string], chosen *string, o TreeOptions) ui.Element {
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
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleTree).Label(label)
	var rows []treeRow
	seen := map[string]bool{}
	// walk drops the folds as it goes: a shut folder's children are not rows
	// this frame, so they cost nothing and the list never scrolls past them.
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
	// Rows are keys to the tree and indices to the list, so the identity
	// moves across here: a column rebuilt for another filter must still
	// stand the cursor on the row it was standing on.
	if o.State != nil {
		o.State.Key = func(i int) any { return rows[i].item.Key }
		o.State.Label = func(i int) string { return rows[i].item.Name }
	}
	root.Children(func() {
		if len(rows) == 0 {
			// No list when there is nothing to list: it grows into the box and
			// pushes the empty state's sentence to the bottom of it.
			o.Empty()
			return
		}
		// The cursor follows the choice, and a choice that fell out of the rows —
		// the note got deleted, the folder shut, the filter moved on — lands on
		// none. Zero would sit the cursor on the first row instead, so the first
		// click there changes nothing and the row answers nobody.
		at := -1
		for i, r := range rows {
			if r.item.Key == *chosen {
				at = i
				break
			}
		}
		// A row is a target: the kernel gives a dragged value to the
		// innermost element that asked for its type, so both DragOver and
		// Drop are read every frame, hover or no hover. The source is not
		// here: it goes on the list's own row through DragRows, because a
		// draggable element inside a row takes the press and the row then
		// stops choosing what it is clicked on. A context menu takes no such
		// risk: its flag is outside the set a press looks for, so the row
		// keeps answering a click and the list keeps its cursor.
		decorate := func(it Item) func(ui.Element) {
			if o.Drop == nil && o.Menu == nil {
				return nil
			}
			return func(row ui.Element) {
				if o.Drop != nil {
					// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
					over, held := ui.DragOver[any](row)
					wants := func(v any) bool { return o.Takes == nil || o.Takes(it.Key, v) }
					if held && wants(over) {
						row.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Style(s.Radius(t.Radius))
					}
					// The kernel hands a value to the innermost row asking for
					// its type, so a row's own refusal is checked here: the drag
					// ends as the miss it was instead of landing on it.
					// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
					if v, ok := ui.Drop[any](row); ok && wants(v) {
						o.Drop(it.Key, v)
						root.SetChanged()
						sound.Play(sound.Drop)
					}
				}
				if o.Menu != nil {
					if build := o.Menu(it.Key); build != nil {
						row.ContextMenu(build)
					}
				}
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
		// TODO(mygo 1.0): VirtualList no longer takes a context: give the key to the element it makes with .Key
		list := VirtualList(label, len(rows), &at, func(i int) {
			it := rows[i].item
			glyph := it.Icon
			if glyph == "" {
				if it.Folder {
					glyph = "folder"
				} else {
					glyph = "file"
				}
			}
			// Kids counts as well: a shut folder whose children the host did
			// not carry this frame still has to say it can be opened. A row
			// borrows its indent and arrow from the helper every tree here
			// uses; everything after the arrow belongs to the row itself.
			branch(root, "Tree", fmt.Sprintf(o.Expand, it.Name), it.Key, rows[i].depth,
				it.foldable(), open, decorate(it), func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					text := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center))
					if o.RowHeight > 0 {
						// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
						text.Style(s.Height(o.RowHeight))
					}
					text.Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent), s.NoShrink(true))
						ui.Text(it.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if it.ShowCount {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(fmt.Sprint(it.Count)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						}
						if it.Trailing != nil {
							it.Trailing()
						}
					})
				})
		}, VirtualListOptions{
			Height:     o.Height,
			State:      o.State,
			RowPadding: o.RowPadding,
			KeepAccent: o.KeepAccent,
			DragRows:   dragRows,
		})
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		list.Style(s.Grow(1)).Style(s.MinHeight(0))
		// The list reports the cursor; the key is what the host keeps. Reading
		// Changed here costs nothing — it is a non-consuming read, and the
		// arrow's own tap was handled inside the row.
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		list.OnChange(func() {
			if valid(at, len(rows)) {
				it := rows[at].item
				*chosen = it.Key
				// The arrow springs a fold; a row's click answers another question.
				// A browser opens the folder it lands on, and only a host that
				// knows what a folder means to it can say so — hence Tap.
				if it.Folder {
					if o.Tap != nil {
						o.Tap(it.Key)
					} else if it.foldable() {
						toggle(open, it.Key)
					}
					root.SetChanged()
				}
				kit.Log("Tree", "chose", "key", it.Key, "depth", rows[at].depth)
			}
		})
	})
	return root
}
