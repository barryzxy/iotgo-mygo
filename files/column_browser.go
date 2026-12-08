package files

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// colRef is one column to show: its depth and the folder path it hangs under.
//
// 列要「按整条路径认身份」而不是按深度认：换祖先时同深度的列其实是另一个文件夹，
// 深度当 key 会让新列复用旧列的选中态。路径随它一起交给 ui.For，键就直接是路径，
// 不必在 key 函数里再读信号；选中项不进 memo，否则点一行也会白重排整排列，
// 行的高亮本来就绑在信号上。
type colRef struct {
	depth int
	path  string
}

// ColumnBrowser shows Finder-style folder columns that slide in; cue Select.
func ColumnBrowser(label string, columns [][]string, selected *[]int) ui.Element {
	c := ui.Current()
	if label == "" || len(columns) == 0 || selected == nil || len(*selected) != len(columns) {
		panic(fmt.Sprintf("files: ColumnBrowser %q needs columns and one selection each", label))
	}
	for i, column := range columns {
		seen := map[string]bool{}
		for _, name := range column {
			if name == "" || seen[name] {
				panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs unique names", label, i))
			}
			seen[name] = true
		}
		if s := (*selected)[i]; len(column) == 0 || s < -1 || s >= len(column) {
			panic(fmt.Sprintf("files: ColumnBrowser %q column %d needs items and a selection or -1", label, i))
		}
	}
	t := ui.Untrack(c.Theme)
	// 选中项镜像成信号：1.0 的视图体只跑一轮，点行之后「下一列露不露、哪一行是亮的」
	// 都得跟着信号走，写宿主切片推不动任何人。
	sel := ptrIntSlice(selected)
	// 露出哪几列是结构，做成 memo 交给 ui.For：选中项一变它就重算，For 按路径认列，
	// 新的那一列因此是「挂上去」而不是整排重建，退场的深度也自然消失。
	shown := ui.NewMemoFunc(func() []colRef {
		picked := sel.Get()
		out := make([]colRef, 0, len(columns))
		for i := range columns {
			if i > 0 && picked[i-1] < 0 {
				break
			}
			// Keyed by its folder path: a new one slides in.
			path := make([]string, i)
			for k := range i {
				path[k] = columns[k][picked[k]]
			}
			out = append(out, colRef{depth: i, path: fmt.Sprintf("%q", path)})
		}
		return out
	}, func(a, b []colRef) bool { return slices.Equal(a, b) })
	root := kit.Card().Style(style.Width(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill), style.Height(t.Space(56))).Children(func() {
			ui.For(shown.Get, func(ref colRef) string { return ref.path }, func(ref colRef) {
				i, column := ref.depth, columns[ref.depth]
				col := ui.ScrollView().Style(style.Width(t.Space(42)), style.Height(style.Fill), style.NoShrink(true), style.Padding(t.Space(1)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 1, 0, 0)).
					FocusGroup(ui.Vertical).Role(ui.RoleList).Key(ref.path)
				kit.Arrive(col, style.Transform{X: t.Space(4)}, 0).Children(func() {
					for j, name := range column {
						// 行的选中态读信号：这一列按路径留着，换了选中项重画的是高亮，不是整列。
						on := func() bool { return sel.Get()[i] == j }
						last := i == len(columns)-1
						row := kit.Press(ui.ButtonBase().Label(name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1), t.Space(1.5)), style.Radius(t.Radius)).Checked(on)).Key(name)
						rowHot := kit.Hover(
							row)

						row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return style.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(t.Accent, unit(on()))
						}, ui.Snappy).Get))
						row.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
						row.Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
								glyph := "folder"
								if last {
									glyph = glyphFor(name)
								}
								ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true))
								ui.Text(name).Style(style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								if !last {
									ui.Icon(icon.Must("chevron-right")).Style(style.Width(12), style.Height(12)).Style(style.NoShrink(true), style.Opacity(0.6))
								}
							})
						})
						row.OnClick(func() {
							if !on() {
								// 先克隆再设：就地改数组信号看不见（判等按元素），
								// 深一层的选中项也要一起作废。
								next := slices.Clone(sel.Peek())
								next[i] = j
								for k := i + 1; k < len(next); k++ {
									next[k] = -1
								}
								sel.Set(next)
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("ColumnBrowser", "selected", "column", i, "index", j)
							}
						})
					}
				})
			})
		})
	})
	return root
}

// glyphFor picks a file icon, or a folder without extension.
func glyphFor(name string) string {
	if g := glyph(name); g != "file" {
		return g
	}
	return "folder"
}
